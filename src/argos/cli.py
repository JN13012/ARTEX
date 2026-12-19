import asyncio
import re
from contextlib import aclosing

import httpx
import typer
from langgraph.errors import GraphRecursionError
from ollama import ResponseError
from pydantic import ValidationError
from rich.console import Console
from rich.prompt import Prompt

from argos.agent.ollama import create_ollama_model, require_complete_ollama_response
from argos.agent.session import ChatSession, TurnError
from argos.config import Settings

app = typer.Typer(help="Argos V2", pretty_exceptions_show_locals=False)
_CONTROL_CHARACTERS = re.compile(r"[\x00-\x08\x0b-\x1f\x7f-\x9f]")


@app.callback()
def main() -> None:
    """Run Argos from a terminal."""


async def _reply(session: ChatSession, prompt: str, console: Console) -> None:
    console.print("Argos> ", end="")
    try:
        async with aclosing(session.stream(prompt)) as tokens:
            async for token in tokens:
                console.print(
                    _CONTROL_CHARACTERS.sub("", token),
                    end="",
                    markup=False,
                    highlight=False,
                    soft_wrap=True,
                )
    finally:
        console.print()


def _run_chat(session: ChatSession, console: Console, errors: Console) -> None:
    console.print("Enter /exit or Ctrl+D to leave. Ctrl+C interrupts the session.")
    with asyncio.Runner() as runner:
        while True:
            try:
                prompt = Prompt.ask("You", console=console).strip()
            except EOFError:
                console.print()
                return
            if prompt == "/exit":
                return
            if not prompt:
                continue

            try:
                runner.run(_reply(session, prompt, console))
            except TurnError as error:
                errors.print(f"Turn incomplete. {error}", markup=False)
            except GraphRecursionError:
                errors.print("Turn incomplete. Graph step limit reached.")
            except (TimeoutError, httpx.TimeoutException):
                errors.print("Turn incomplete. Model response timed out.")
            except ResponseError as error:
                errors.print(
                    f"Turn incomplete. Ollama rejected the request (HTTP {error.status_code}). "
                    "Check that the configured model is installed and supports tools.",
                    markup=False,
                )
            except (ConnectionError, httpx.TransportError):
                errors.print("Turn incomplete. Check that the local Ollama server is reachable.")
            except ValueError:
                errors.print("Turn incomplete. Ollama returned an invalid response.")


@app.command()
def chat() -> None:
    """Start an interactive session with a local Ollama model."""
    console = Console()
    errors = Console(stderr=True, highlight=False)
    try:
        settings = Settings()
    except ValidationError as error:
        for issue in error.errors(include_input=False, include_context=False):
            field = ".".join(str(part) for part in issue["loc"])
            errors.print(f"Invalid ARGOS_{field.upper()}. {issue['msg']}", markup=False)
        raise typer.Exit(2) from None

    try:
        session = ChatSession(
            create_ollama_model(settings), settings, middleware=[require_complete_ollama_response]
        )
        _run_chat(session, console, errors)
    except KeyboardInterrupt:
        errors.print("Session interrupted. Any partial answer was discarded.")
        raise typer.Exit(130) from None
    except Exception as error:
        errors.print(f"Session failed ({type(error).__name__}).", markup=False)
        raise typer.Exit(1) from None
