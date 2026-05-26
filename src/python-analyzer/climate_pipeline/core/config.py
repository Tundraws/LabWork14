from __future__ import annotations

from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Runtime settings for the Python analysis services."""

    model_config = SettingsConfigDict(env_file=".env", env_prefix="", str_strip_whitespace=True)

    nats_url: str = Field(default="nats://localhost:4222", alias="NATS_URL")
    nats_subject: str = Field(default="climate.windows", alias="NATS_SUBJECT")
    arrow_input_path: str = Field(default="data/climate_windows.arrow", alias="ARROW_INPUT_PATH")
    parquet_output_path: str = Field(default="data/climate_windows.parquet", alias="PARQUET_OUTPUT_PATH")
    plot_output_dir: str = Field(default="data/plots", alias="PLOT_OUTPUT_DIR")
    dashboard_refresh_seconds: int = Field(default=5, ge=1, le=120, alias="DASHBOARD_REFRESH_SECONDS")


def get_settings() -> Settings:
    """Create settings object without module-level mutable state."""

    return Settings()
