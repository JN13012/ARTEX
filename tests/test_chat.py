import asyncio
import json
from collections.abc import AsyncIterator, Callable
from contextlib import aclosing
from functools import partial

import httpx
import pytest
from langchain_ollama import ChatOllama
from langgraph.errors import GraphRecursionError
from langsmith import get_tracing_context
from pydantic import ValidationError
from rich.prompt import Prompt
from typer.testing import CliRunner

from argos import cli
from argos.agent import ollama
from argos.agent.ollama import create_ollama_model, require_complete_ollama_response
from argos.agent.session import ChatSession, TurnError
from argos.config import Settings


def message(content: str = "", **kwargs: object) -> dict:
    return {"message": {"role": "assistant", "content": content, **kwargs}, "done": False}


def stream_response(*chunks: dict) -> httpx.Response:
    return httpx.Response(200, text="".join(json.dumps(chunk) + "\n" for chunk in chunks))


def answer(text: str) -> httpx.Response:
    return stream_response(message(text), {**message(), "done": True, "done_reason": "stop"})


def tool_call() -> httpx.Response:
    call = {"function": {"name": "minutes_to_seconds", "arguments": {"minutes": 137}}}
    return stream_response(
        message(tool_calls=[call]), {**message(), "done": True, "done_reason": "stop"}
    )


@pytest.fixture
def mock_ollama(monkeypatch: pytest.MonkeyPatch) -> Callable:
    def install(handler: Callable[[httpx.Request], httpx.Response]) -> None:
        monkeypatch.setattr(
            ollama,
            "ChatOllama",
            partial(ChatOllama, async_client_kwargs={"transport": httpx.MockTransport(handler)}),
        )

    return install


def make_session(settings: Settings | None = None) -> ChatSession:
    settings = settings or Settings()
    return ChatSession(
        create_ollama_model(settings), settings, middleware=[require_complete_ollama_response]
    )


async def complete(session: ChatSession, prompt: str) -> str:
    async with aclosing(session.stream(prompt)) as tokens:
        return "".join([token async for token in tokens])


def test_cli_tool_result_and_history(
    mock_ollama: Callable, monkeypatch: pytest.MonkeyPatch
) -> None:
    monkeypatch.setenv("ARGOS_OLLAMA_MODEL", "test-model:1")
    monkeypatch.setenv("ARGOS_OLLAMA_URL", "http://127.0.0.1:23456")
    monkeypatch.setenv("HTTPS_PROXY", "http://proxy.invalid")
    monkeypatch.setenv("OLLAMA_API_KEY", "synthetic-provider-secret")
    monkeypatch.setenv("LANGSMITH_TRACING", "true")
    monkeypatch.setenv("LANGCHAIN_TRACING_V2", "true")
    requests = []

    def respond(request: httpx.Request) -> httpx.Response:
        assert str(request.url) == "http://127.0.0.1:23456/api/chat"
        assert "authorization" not in request.headers
        assert get_tracing_context()["enabled"] is False
        body = json.loads(request.content)
        assert body["stream"] is True
        assert body["model"] == "test-model:1"
        assert body["options"]["num_predict"] == 1024
        assert [tool["function"]["name"] for tool in body["tools"]] == ["minutes_to_seconds"]
        requests.append(body["messages"])

        if len(requests) == 1:
            return tool_call()
        assert [(entry["role"], entry.get("content", "")) for entry in body["messages"]][1:4] == [
            ("user", "Convertis 137 minutes"),
            ("assistant", ""),
            ("tool", "8220"),
        ]
        if len(requests) == 2:
            return answer("8220 secondes")
        assert body["messages"][-2]["content"] == "8220 secondes"
        return answer("Le résultat était 8220.")

    mock_ollama(respond)
    result = CliRunner().invoke(
        cli.app, ["chat"], input="Convertis 137 minutes\nRappelle le résultat\n/exit\n"
    )

    assert result.exit_code == 0, result.output
    assert len(requests) == 3
    assert "8220 secondes" in result.stdout
    assert "Le résultat était 8220." in result.stdout
    assert not result.stderr


class _GatedStream(httpx.AsyncByteStream):
    def __init__(self) -> None:
        self.release = asyncio.Event()
        self.closed = False

    async def __aiter__(self) -> AsyncIterator[bytes]:
        yield (json.dumps(message("Premier ")) + "\n").encode()
        await self.release.wait()
        yield (json.dumps({**message("fragment"), "done": True}) + "\n").encode()

    async def aclose(self) -> None:
        self.closed = True


def test_stream_immediately_then_finish(mock_ollama: Callable) -> None:
    async def run() -> None:
        stream = _GatedStream()
        mock_ollama(lambda _: httpx.Response(200, stream=stream))
        async with aclosing(make_session().stream("Question")) as tokens:
            async with asyncio.timeout(2):
                assert await anext(tokens) == "Premier "
            stream.release.set()
            assert [token async for token in tokens] == ["fragment"]
        assert stream.closed

    asyncio.run(run())


@pytest.mark.parametrize("interrupt", [False, True], ids=["timeout", "cancellation"])
def test_failed_turn_preserves_previous_history(mock_ollama: Callable, interrupt: bool) -> None:
    async def run() -> None:
        stream = _GatedStream()

        def respond(request: httpx.Request) -> httpx.Response:
            messages = json.loads(request.content)["messages"]
            match messages[-1]["content"]:
                case "First":
                    return answer("Kept")
                case "Abandoned":
                    return httpx.Response(200, stream=stream)
                case _:
                    assert [entry["content"] for entry in messages[1:]] == ["First", "Kept", "Next"]
                    return answer("Recovered")

        mock_ollama(respond)
        settings = Settings(turn_timeout_seconds=5 if interrupt else 0.5)
        session = make_session(settings)
        assert await complete(session, "First") == "Kept"

        first_token = asyncio.Event()

        async def consume() -> None:
            async with aclosing(session.stream("Abandoned")) as tokens:
                async for _ in tokens:
                    first_token.set()

        task = asyncio.create_task(consume())
        await asyncio.wait_for(first_token.wait(), timeout=1)
        if interrupt:
            task.cancel()
        with pytest.raises(asyncio.CancelledError if interrupt else TimeoutError):
            await task
        assert stream.closed
        assert await complete(session, "Next") == "Recovered"

    asyncio.run(run())


@pytest.mark.parametrize(
    ("response", "error"),
    [
        (lambda: stream_response(message("Partiel")), "stream ended prematurely"),
        (
            lambda: stream_response({**message("Partiel"), "done": True, "done_reason": "length"}),
            "output token limit",
        ),
        (lambda: answer(""), "no complete final answer"),
    ],
)
def test_incomplete_response(
    mock_ollama: Callable, response: Callable[[], httpx.Response], error: str
) -> None:
    mock_ollama(lambda _: response())
    with pytest.raises(TurnError, match=error):
        asyncio.run(complete(make_session(), "Question"))


def test_limits_and_session_isolation(mock_ollama: Callable) -> None:
    async def run() -> None:
        histories = []

        def respond(request: httpx.Request) -> httpx.Response:
            messages = json.loads(request.content)["messages"]
            histories.append([entry["content"] for entry in messages[1:]])
            return answer("Answer")

        mock_ollama(respond)
        settings = Settings(max_prompt_chars=5, max_session_turns=1)
        first = make_session(settings)
        second = make_session(settings)
        with pytest.raises(TurnError, match="between 1 and 5"):
            await complete(first, "Long question")
        assert await complete(first, "First") == "Answer"
        with pytest.raises(TurnError, match="Session turn limit"):
            await complete(first, "Again")
        assert await complete(second, "Other") == "Answer"
        assert histories == [["First"], ["Other"]]

    asyncio.run(run())


def test_graph_budget(mock_ollama: Callable) -> None:
    mock_ollama(lambda _: tool_call())
    with pytest.raises(GraphRecursionError):
        asyncio.run(complete(make_session(Settings(graph_step_limit=3)), "Loop"))


@pytest.mark.parametrize(
    ("status", "expected"),
    [(302, "Ollama rejected"), (404, "configured model is installed")],
)
def test_cli_rejects_redirect_and_hides_provider_error(
    mock_ollama: Callable, status: int, expected: str
) -> None:
    def respond(request: httpx.Request) -> httpx.Response:
        assert request.url.host == "127.0.0.1"
        return httpx.Response(
            status, headers={"Location": "https://external.invalid"}, text="secret details"
        )

    mock_ollama(respond)
    result = CliRunner().invoke(cli.app, ["chat"], input="Question\n/exit\n")
    assert result.exit_code == 0
    assert expected in result.stderr
    assert "secret details" not in result.output


def test_cli_hides_terminal_controls(mock_ollama: Callable) -> None:
    mock_ollama(lambda _: answer("\x1b]title\x07[bold]text"))
    result = CliRunner().invoke(cli.app, ["chat"], input="Question\n")
    assert result.exit_code == 0
    assert "[bold]text" in result.stdout
    assert "\x1b" not in result.stdout
    assert "\x07" not in result.stdout


def test_cli_interrupt_reports_exit_status(monkeypatch: pytest.MonkeyPatch) -> None:
    def interrupt(*args: object, **kwargs: object) -> str:
        raise KeyboardInterrupt

    monkeypatch.setattr(Prompt, "ask", interrupt)
    result = CliRunner().invoke(cli.app, ["chat"])
    assert result.exit_code == 130
    assert "Session interrupted" in result.stderr


@pytest.mark.parametrize(
    "url",
    ["https://example.com", "http://user:secret@localhost", "http://localhost/api"],
)
def test_rejects_non_local_or_ambiguous_endpoint(url: str) -> None:
    with pytest.raises(ValidationError, match="loopback Ollama URL"):
        Settings(ollama_url=url)


def test_cli_invalid_environment_redacts_value(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("ARGOS_OLLAMA_URL", "http://user:secret@localhost")
    result = CliRunner().invoke(cli.app, ["chat"])
    assert result.exit_code == 2
    assert "ARGOS_OLLAMA_URL" in result.stderr
    assert "secret" not in result.output
