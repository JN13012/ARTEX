import asyncio
from collections.abc import AsyncIterator, Sequence
from contextlib import aclosing

from langchain.agents import create_agent
from langchain.agents.middleware import AgentMiddleware
from langchain_core.language_models import BaseChatModel
from langchain_core.messages import AIMessage, BaseMessage, HumanMessage
from langsmith import tracing_context

from argos.agent.tools import minutes_to_seconds
from argos.config import Settings


class TurnError(Exception):
    """The conversation turn could not be completed."""


class ChatSession:
    """Owns the completed turns of a single in-memory conversation."""

    def __init__(
        self,
        model: BaseChatModel,
        settings: Settings,
        *,
        middleware: Sequence[AgentMiddleware] = (),
    ) -> None:
        self._agent = create_agent(
            model,
            tools=[minutes_to_seconds],
            system_prompt=(
                "You are Argos, a local assistant. Reply in the user's language. "
                "For conversions from whole minutes to seconds, use minutes_to_seconds "
                "and report its result."
            ),
            middleware=middleware,
        )
        self._settings = settings
        self._history: list[BaseMessage] = []
        self._completed_turns = 0

    async def stream(self, prompt: str) -> AsyncIterator[str]:
        if not prompt.strip() or len(prompt) > self._settings.max_prompt_chars:
            raise TurnError(
                f"Input must contain between 1 and {self._settings.max_prompt_chars} characters."
            )
        if self._completed_turns >= self._settings.max_session_turns:
            raise TurnError("Session turn limit reached. Start a new session to continue.")

        messages = [*self._history, HumanMessage(content=prompt)]
        events = self._agent.astream(
            {"messages": messages},
            config={"recursion_limit": self._settings.graph_step_limit},
            stream_mode=["messages", "values"],
            version="v2",
        )
        # Publish history only after the stream has closed successfully.
        with tracing_context(enabled=False):
            async with asyncio.timeout(self._settings.turn_timeout_seconds), aclosing(events):
                async for event in events:
                    if event["type"] == "values":
                        messages = event["data"]["messages"]
                    elif event["type"] == "messages":
                        message, _ = event["data"]
                        if isinstance(message, AIMessage) and message.text:
                            yield message.text

        final = messages[-1]
        if not isinstance(final, AIMessage) or not final.text.strip() or final.tool_calls:
            raise TurnError("The model returned no complete final answer.")
        self._history = messages
        self._completed_turns += 1
