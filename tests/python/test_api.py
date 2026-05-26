from __future__ import annotations

from fastapi.testclient import TestClient

from climate_pipeline.api.app import create_app
from climate_pipeline.core.config import Settings


def test_health_endpoint_returns_ok(tmp_path) -> None:
    settings = Settings(
        ARROW_INPUT_PATH=str(tmp_path / "missing.arrow"),
        PARQUET_OUTPUT_PATH=str(tmp_path / "out.parquet"),
    )
    app = create_app(settings)

    response = TestClient(app).get("/healthz")

    assert response.status_code == 200
    assert response.json() == {"status": "ok"}
