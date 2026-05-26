from __future__ import annotations

from pathlib import Path

import matplotlib.pyplot as plt
import polars as pl


class PlotService:
    """Creates reproducible static charts for review bots and README examples."""

    def create(self, frame: pl.DataFrame, output_dir: Path) -> list[Path]:
        output_dir.mkdir(parents=True, exist_ok=True)
        if frame.is_empty():
            return []
        files = [
            self._temperature_series(frame, output_dir / "temperature_series.png"),
            self._cloud_histogram(frame, output_dir / "cloud_distribution.png"),
        ]
        return files

    def _temperature_series(self, frame: pl.DataFrame, path: Path) -> Path:
        pivot = frame.sort("window_start")
        plt.figure(figsize=(10, 5))
        for shard_id in pivot["shard_id"].unique().to_list():
            shard = pivot.filter(pl.col("shard_id") == shard_id)
            plt.plot(shard["window_start"], shard["average_temperature"], label=f"shard {shard_id}")
        plt.title("Средняя температура по временным окнам")
        plt.xlabel("Окно")
        plt.ylabel("Температура, C")
        plt.legend()
        plt.tight_layout()
        plt.savefig(path)
        plt.close()
        return path

    def _cloud_histogram(self, frame: pl.DataFrame, path: Path) -> Path:
        plt.figure(figsize=(8, 5))
        plt.hist(frame["average_cloud_score"].to_list(), bins=12)
        plt.title("Распределение облачности")
        plt.xlabel("Cloud score")
        plt.ylabel("Количество окон")
        plt.tight_layout()
        plt.savefig(path)
        plt.close()
        return path
