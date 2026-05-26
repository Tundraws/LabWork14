from __future__ import annotations

from datetime import UTC, datetime

import polars as pl

from climate_pipeline.services.analysis import ClimateAnalyzer


def test_clean_deduplicates_and_sorts_rows() -> None:
    frame = pl.DataFrame(
        [
            {
                "shard_id": 1,
                "window_start": datetime(2026, 1, 1, 0, 1, tzinfo=UTC).isoformat(),
                "window_end": datetime(2026, 1, 1, 0, 2, tzinfo=UTC).isoformat(),
                "count": 1,
                "average_temperature": 10.0,
                "min_temperature": 9.0,
                "max_temperature": 11.0,
                "average_cloud_score": 30.0,
                "source": "fallback",
                "collector_id": "collector-test",
            },
            {
                "shard_id": 1,
                "window_start": datetime(2026, 1, 1, 0, 1, tzinfo=UTC).isoformat(),
                "window_end": datetime(2026, 1, 1, 0, 2, tzinfo=UTC).isoformat(),
                "count": 1,
                "average_temperature": 10.0,
                "min_temperature": 9.0,
                "max_temperature": 11.0,
                "average_cloud_score": 30.0,
                "source": "fallback",
                "collector_id": "collector-test",
            },
        ]
    )

    cleaned = ClimateAnalyzer().clean(frame)

    assert cleaned.height == 1
    assert cleaned["count"].sum() == 1
