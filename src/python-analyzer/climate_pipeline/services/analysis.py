from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from time import perf_counter

import duckdb
import polars as pl
import pyarrow.ipc as ipc

from climate_pipeline.services.schemas import ClimateWindow
from climate_pipeline.services.rust_validation import create_validator


@dataclass(frozen=True)
class AnalysisResult:
    rows: int
    polars_ms: float
    duckdb_ms: float
    parquet_path: Path
    summary: list[dict[str, object]]


class ClimateAnalyzer:
    """Loads Arrow aggregates, validates them and runs analytical queries."""

    def load_arrow(self, path: Path) -> pl.DataFrame:
        if not path.exists():
            return pl.DataFrame(schema=self._schema())
        with path.open("rb") as file:
            reader = ipc.open_stream(file)
            table = reader.read_all()
        return pl.from_arrow(table)

    def clean(self, frame: pl.DataFrame) -> pl.DataFrame:
        if frame.is_empty():
            return frame
        validator = create_validator()
        records = []
        for row in frame.to_dicts():
            record = ClimateWindow.model_validate(row)
            validator.validate(record)
            records.append(record)
        cleaned = pl.DataFrame([record.model_dump(mode="json") for record in records])
        return (
            cleaned.unique(subset=["shard_id", "window_start", "collector_id"])
            .with_columns(
                pl.col("window_start").str.to_datetime(time_zone="UTC"),
                pl.col("window_end").str.to_datetime(time_zone="UTC"),
            )
            .sort(["window_start", "shard_id"])
        )

    def analyze(self, arrow_path: Path, parquet_path: Path) -> AnalysisResult:
        raw = self.load_arrow(arrow_path)
        cleaned = self.clean(raw)
        parquet_path.parent.mkdir(parents=True, exist_ok=True)
        cleaned.write_parquet(parquet_path)

        start = perf_counter()
        polars_summary = (
            cleaned.group_by("shard_id")
            .agg(
                pl.col("average_temperature").mean().alias("avg_temperature"),
                pl.col("average_temperature").min().alias("min_avg_temperature"),
                pl.col("average_temperature").max().alias("max_avg_temperature"),
                pl.col("count").sum().alias("observations"),
            )
            .sort("shard_id")
            if not cleaned.is_empty()
            else pl.DataFrame()
        )
        polars_ms = (perf_counter() - start) * 1000

        start = perf_counter()
        with duckdb.connect(database=":memory:") as conn:
            duckdb_rows = conn.execute(
                """
                SELECT shard_id,
                       avg(average_temperature) AS avg_temperature,
                       min(min_temperature) AS min_temperature,
                       max(max_temperature) AS max_temperature,
                       sum(count) AS observations
                FROM read_parquet(?)
                WHERE count > 0
                GROUP BY shard_id
                ORDER BY avg_temperature DESC
                """,
                [str(parquet_path)],
            ).fetchall()
        duckdb_ms = (perf_counter() - start) * 1000

        summary = polars_summary.to_dicts()
        if not summary and duckdb_rows:
            summary = [{"shard_id": row[0], "avg_temperature": row[1]} for row in duckdb_rows]
        return AnalysisResult(
            rows=cleaned.height,
            polars_ms=polars_ms,
            duckdb_ms=duckdb_ms,
            parquet_path=parquet_path,
            summary=summary,
        )

    @staticmethod
    def _schema() -> dict[str, pl.DataType]:
        return {
            "shard_id": pl.Int64,
            "window_start": pl.String,
            "window_end": pl.String,
            "count": pl.Int64,
            "average_temperature": pl.Float64,
            "min_temperature": pl.Float64,
            "max_temperature": pl.Float64,
            "average_cloud_score": pl.Float64,
            "source": pl.String,
            "collector_id": pl.String,
        }
