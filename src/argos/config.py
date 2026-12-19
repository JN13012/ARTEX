from typing import Annotated

from pydantic import AnyHttpUrl, Field, StringConstraints, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_prefix="ARGOS_", hide_input_in_errors=True)

    ollama_url: AnyHttpUrl = AnyHttpUrl("http://127.0.0.1:11434")
    ollama_model: Annotated[
        str, StringConstraints(strip_whitespace=True, min_length=1, max_length=128)
    ] = "qwen2.5:1.5b"
    turn_timeout_seconds: Annotated[float, Field(gt=0, le=600)] = 120
    graph_step_limit: Annotated[int, Field(ge=3, le=50)] = 12
    max_output_tokens: Annotated[int, Field(ge=1, le=8192)] = 1024
    max_prompt_chars: Annotated[int, Field(ge=1, le=32000)] = 4000
    max_session_turns: Annotated[int, Field(ge=1, le=100)] = 20

    @field_validator("ollama_url")
    @classmethod
    def validate_ollama_url(cls, value: AnyHttpUrl) -> AnyHttpUrl:
        if (
            value.host not in {"127.0.0.1", "[::1]", "localhost"}
            or value.username is not None
            or value.password is not None
            or value.query is not None
            or value.fragment is not None
            or value.path not in {None, "/"}
        ):
            raise ValueError("use a loopback Ollama URL without credentials, path or parameters")
        return value

    @field_validator("ollama_model")
    @classmethod
    def validate_ollama_model(cls, value: str) -> str:
        if value.lower().endswith((":cloud", "-cloud")):
            raise ValueError("choose a locally installed Ollama model")
        return value
