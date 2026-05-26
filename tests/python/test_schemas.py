from __future__ import annotations

from datetime import UTC, datetime, timedelta

import pytest
from pydantic import ValidationError

from climate_pipeline.services.schemas import ClimateWindow


def valid_payload() -> dict[str, object]:
    start = datetime(2026, 1, 1, tzinfo=UTC)
    return {
        "shard_id": 1,
        "window_start": start,
        "window_end": start + timedelta(seconds=30),
        "count": 3,
        "average_temperature": 12.5,
        "min_temperature": 11.0,
        "max_temperature": 14.0,
        "average_cloud_score": 42.0,
        "source": "fallback",
        "collector_id": "collector-test",
        "processing_time_ms": 10,
    }


def test_climate_window_accepts_valid_payload() -> None:
    window = ClimateWindow.model_validate(valid_payload())

    assert window.count > 0
    assert window.min_temperature <= window.average_temperature <= window.max_temperature


@pytest.mark.parametrize(
    ("field", "value"),
    [
        ("shard_id", -1),
        ("count", 0),
        ("average_temperature", 100.0),
        ("average_cloud_score", 101.0),
        ("collector_id", ""),
    ],
)
def test_climate_window_rejects_invalid_boundaries(field: str, value: object) -> None:
    payload = valid_payload()
    payload[field] = value

    with pytest.raises(ValidationError):
        ClimateWindow.model_validate(payload)
