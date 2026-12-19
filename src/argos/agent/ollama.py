from collections.abc import Awaitable, Callable, Generator

import httpx
from langchain.agents.middleware import ModelRequest, ModelResponse, wrap_model_call
from langchain_ollama import ChatOllama

from argos.agent.session import TurnError
from argos.config import Settings


class _LocalAuth(httpx.Auth):
    def auth_flow(self, request: httpx.Request) -> Generator[httpx.Request, httpx.Response]:
        # The Ollama SDK otherwise forwards OLLAMA_API_KEY from the environment.
        request.headers.pop("authorization", None)
        yield request


def create_ollama_model(settings: Settings) -> ChatOllama:
    return ChatOllama(
        model=settings.ollama_model,
        base_url=str(settings.ollama_url),
        num_predict=settings.max_output_tokens,
        client_kwargs={"trust_env": False, "follow_redirects": False, "auth": _LocalAuth()},
    )


@wrap_model_call
async def require_complete_ollama_response(
    request: ModelRequest,
    handler: Callable[[ModelRequest], Awaitable[ModelResponse]],
) -> ModelResponse:
    response = await handler(request)
    for message in response.result:
        metadata = message.response_metadata
        if metadata.get("done_reason") == "length":
            raise TurnError("The Ollama output token limit was reached.")
        if metadata.get("done") is not True:
            raise TurnError("The Ollama response stream ended prematurely.")
    return response
