from typing import Annotated

from langchain_core.tools import tool
from pydantic import Field


@tool
def minutes_to_seconds(minutes: Annotated[int, Field(strict=True, ge=0, le=1_000_000)]) -> int:
    """Convert a non-negative whole number of minutes to seconds."""
    return minutes * 60
