from __future__ import annotations

from typing import Protocol

from climate_pipeline.services.schemas import ClimateWindow


class WindowValidator(Protocol):
    """Validation boundary used by analysis services."""

    def validate(self, window: ClimateWindow) -> None:
        """Raise ValueError when a window is invalid."""


class PydanticWindowValidator:
    """Portable fallback validator used when Rust extension is not installed."""

    def validate(self, window: ClimateWindow) -> None:
        ClimateWindow.model_validate(window.model_dump())


class RustWindowValidator:
    """Optional PyO3 adapter around the Rust climate_validator module."""

    def __init__(self) -> None:
        import climate_validator

        self._module = climate_validator

    def validate(self, window: ClimateWindow) -> None:
        self._module.validate_climate_record(
            0.0,
            0.0,
            window.average_temperature,
            window.average_cloud_score,
        )


def create_validator() -> WindowValidator:
    """Prefer Rust/PyO3 validation and gracefully fallback to Pydantic."""

    try:
        return RustWindowValidator()
    except ImportError:
        return PydanticWindowValidator()
