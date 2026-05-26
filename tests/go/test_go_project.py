from __future__ import annotations

from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]


def test_go_collector_has_thin_main_and_run_function() -> None:
    main_go = ROOT / "src" / "go-collector" / "cmd" / "collector" / "main.go"
    app_go = ROOT / "src" / "go-collector" / "internal" / "app" / "app.go"

    assert "func main()" in main_go.read_text(encoding="utf-8")
    assert "func Run(ctx context.Context" in app_go.read_text(encoding="utf-8")


def test_go_collector_exposes_health_and_metrics_endpoints() -> None:
    server_go = ROOT / "src" / "go-collector" / "internal" / "metrics" / "server.go"
    content = server_go.read_text(encoding="utf-8")

    assert "/healthz" in content
    assert "/metrics" in content
