from __future__ import annotations

from pathlib import Path

from climate_pipeline.core.config import get_settings
from climate_pipeline.services.analysis import ClimateAnalyzer
from climate_pipeline.visualization.plots import PlotService


def main() -> None:
    settings = get_settings()
    analyzer = ClimateAnalyzer()
    result = analyzer.analyze(Path(settings.arrow_input_path), Path(settings.parquet_output_path))
    frame = analyzer.clean(analyzer.load_arrow(Path(settings.arrow_input_path)))
    plots = PlotService().create(frame, Path(settings.plot_output_dir))
    print(f"rows={result.rows}")
    print(f"polars_ms={result.polars_ms:.3f}")
    print(f"duckdb_ms={result.duckdb_ms:.3f}")
    print(f"parquet={result.parquet_path}")
    print("plots=" + ",".join(str(path) for path in plots))


if __name__ == "__main__":
    main()
