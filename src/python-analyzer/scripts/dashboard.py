from __future__ import annotations

from pathlib import Path

import streamlit as st
from streamlit_autorefresh import st_autorefresh

from climate_pipeline.core.config import get_settings
from climate_pipeline.services.analysis import ClimateAnalyzer


def main() -> None:
    settings = get_settings()
    st.set_page_config(page_title="Climate Pipeline", layout="wide")
    st_autorefresh(interval=settings.dashboard_refresh_seconds * 1000, key="climate-refresh")
    analyzer = ClimateAnalyzer()
    frame = analyzer.clean(analyzer.load_arrow(Path(settings.arrow_input_path)))
    st.title("Анализ климатических изменений")
    st.metric("Окон агрегации", frame.height)
    if frame.is_empty():
        st.info("Данные ещё не поступили от Go-сборщика.")
        return
    st.line_chart(frame.to_pandas(), x="window_start", y="average_temperature", color="shard_id")
    st.dataframe(frame.to_pandas(), use_container_width=True)


if __name__ == "__main__":
    main()
