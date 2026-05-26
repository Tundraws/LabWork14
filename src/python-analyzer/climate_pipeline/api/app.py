from __future__ import annotations

from contextlib import asynccontextmanager
from pathlib import Path
from typing import AsyncIterator

from fastapi import Depends, FastAPI

from climate_pipeline.core.config import Settings, get_settings
from climate_pipeline.core.telemetry import configure_tracing
from climate_pipeline.services.analysis import ClimateAnalyzer


@asynccontextmanager
async def lifespan(_: FastAPI) -> AsyncIterator[None]:
    configure_tracing("python-climate-analyzer")
    yield


def create_app(settings: Settings | None = None) -> FastAPI:
    app_settings = settings or get_settings()
    app = FastAPI(title="Climate Pipeline Dashboard API", version="0.1.0", lifespan=lifespan)

    def settings_dependency() -> Settings:
        return app_settings

    @app.get("/healthz")
    async def healthz() -> dict[str, str]:
        return {"status": "ok"}

    @app.get("/summary")
    async def summary(current: Settings = Depends(settings_dependency)) -> dict[str, object]:
        result = ClimateAnalyzer().analyze(
            Path(current.arrow_input_path),
            Path(current.parquet_output_path),
        )
        return {
            "rows": result.rows,
            "parquet_path": str(result.parquet_path),
            "polars_ms": round(result.polars_ms, 3),
            "duckdb_ms": round(result.duckdb_ms, 3),
            "summary": result.summary,
        }

    return app


app = create_app()
