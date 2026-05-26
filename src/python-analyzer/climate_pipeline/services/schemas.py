from __future__ import annotations

from datetime import datetime
from typing import Literal

from pydantic import BaseModel, ConfigDict, Field


class ClimateWindow(BaseModel):
    """Validated aggregate received from Go collector."""

    model_config = ConfigDict(str_strip_whitespace=True)

    shard_id: int = Field(ge=0)
    window_start: datetime
    window_end: datetime
    count: int = Field(gt=0)
    average_temperature: float = Field(ge=-90, le=70)
    min_temperature: float = Field(ge=-90, le=70)
    max_temperature: float = Field(ge=-90, le=70)
    average_cloud_score: float = Field(ge=0, le=100)
    source: Literal["nasa-earth-observatory", "fallback"]
    collector_id: str = Field(min_length=1, max_length=64)
    processing_time_ms: int = Field(ge=0, default=0)
