from __future__ import annotations

import argparse
import asyncio
import csv
import json
import os
import subprocess
import time
from dataclasses import dataclass
from pathlib import Path
from time import perf_counter

import aiohttp
import matplotlib.pyplot as plt
import psutil
from aiohttp import web


@dataclass(frozen=True)
class BenchmarkResult:
    collector: str
    requests: int
    elapsed_ms: float
    requests_per_second: float
    memory_peak_mb: float
    cpu_percent: float
    successful_status: int


async def mock_nasa_handler(_: web.Request) -> web.Response:
    return web.json_response({"id": "mock-nasa-asset", "date": "2026-01-01T00:00:00Z"})


async def start_mock_server() -> tuple[web.AppRunner, str]:
    app = web.Application()
    app.router.add_get("/nasa", mock_nasa_handler)
    runner = web.AppRunner(app)
    await runner.setup()
    site = web.TCPSite(runner, "127.0.0.1", 0)
    await site.start()
    sockets = site._server.sockets
    if not sockets:
        raise RuntimeError("mock benchmark server did not expose a socket")
    port = sockets[0].getsockname()[1]
    return runner, f"http://127.0.0.1:{port}/nasa"


async def fetch(session: aiohttp.ClientSession, url: str, semaphore: asyncio.Semaphore) -> int:
    async with semaphore:
        async with session.get(url) as response:
            await response.read()
            return response.status


async def run_python_benchmark(url: str, repeat: int, concurrency: int) -> BenchmarkResult:
    process = psutil.Process(os.getpid())
    started_cpu = process.cpu_times()
    started = perf_counter()
    statuses: list[int] = []
    memory_peak = process.memory_info().rss
    timeout = aiohttp.ClientTimeout(total=8)
    connector = aiohttp.TCPConnector(limit=concurrency)
    semaphore = asyncio.Semaphore(concurrency)
    async with aiohttp.ClientSession(timeout=timeout, connector=connector) as session:
        tasks = [fetch(session, url, semaphore) for _ in range(repeat)]
        for task in asyncio.as_completed(tasks):
            status = await task
            statuses.append(status)
            memory_peak = max(memory_peak, process.memory_info().rss)
    elapsed_ms = (perf_counter() - started) * 1000
    finished_cpu = process.cpu_times()
    cpu_seconds = (finished_cpu.user + finished_cpu.system) - (
        started_cpu.user + started_cpu.system
    )
    cpu_percent = cpu_seconds / (elapsed_ms / 1000) / max(1, os.cpu_count() or 1) * 100
    return BenchmarkResult(
        collector="python-asyncio-aiohttp",
        requests=repeat,
        elapsed_ms=elapsed_ms,
        requests_per_second=repeat / (elapsed_ms / 1000),
        memory_peak_mb=memory_peak / 1024 / 1024,
        cpu_percent=cpu_percent,
        successful_status=sum(1 for status in statuses if 200 <= status < 300),
    )


def run_go_benchmark(
    url: str,
    repeat: int,
    concurrency: int,
    go_collector_dir: Path,
) -> BenchmarkResult:
    command = [
        "go",
        "run",
        "./cmd/collector",
        "--benchmark",
        "-url",
        url,
        "-repeat",
        str(repeat),
        "-concurrency",
        str(concurrency),
    ]
    root = go_collector_dir.parents[1]
    cache_dir = root / ".cache" / "go-build"
    cache_dir.mkdir(parents=True, exist_ok=True)
    env = os.environ.copy()
    env["GOCACHE"] = str(cache_dir)
    started = perf_counter()
    process = subprocess.Popen(
        command,
        cwd=go_collector_dir,
        env=env,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    ps_process = psutil.Process(process.pid)
    memory_peak = 0
    started_cpu = ps_process.cpu_times()
    while process.poll() is None:
        try:
            memory_peak = max(memory_peak, ps_process.memory_info().rss)
        except psutil.Error:
            pass
        time.sleep(0.01)
    stdout, stderr = process.communicate()
    if process.returncode != 0:
        raise subprocess.CalledProcessError(process.returncode, command, stdout, stderr)
    elapsed_ms = (perf_counter() - started) * 1000
    try:
        finished_cpu = ps_process.cpu_times()
        cpu_seconds = (finished_cpu.user + finished_cpu.system) - (
            started_cpu.user + started_cpu.system
        )
    except psutil.Error:
        cpu_seconds = 0.0
    payload = json.loads(stdout)
    return BenchmarkResult(
        collector=str(payload["collector"]),
        requests=int(payload["requests"]),
        elapsed_ms=float(payload["elapsed_ms"]),
        requests_per_second=float(payload["requests_per_second"]),
        memory_peak_mb=max(memory_peak / 1024 / 1024, float(payload["memory_peak_mb"])),
        cpu_percent=max(
            cpu_seconds / (elapsed_ms / 1000) / max(1, os.cpu_count() or 1) * 100,
            float(payload["cpu_percent"]),
        ),
        successful_status=int(payload["successful_status"]),
    )


def write_csv(results: list[BenchmarkResult], path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", newline="", encoding="utf-8") as file:
        writer = csv.DictWriter(
            file,
            fieldnames=[
                "collector",
                "requests",
                "elapsed_ms",
                "requests_per_second",
                "memory_peak_mb",
                "cpu_percent",
                "successful_status",
            ],
        )
        writer.writeheader()
        for result in results:
            writer.writerow(result.__dict__)


def write_charts(results: list[BenchmarkResult], output_dir: Path) -> list[Path]:
    output_dir.mkdir(parents=True, exist_ok=True)
    labels = [result.collector for result in results]
    rps = [result.requests_per_second for result in results]
    memory = [result.memory_peak_mb for result in results]
    cpu = [result.cpu_percent for result in results]

    throughput_path = output_dir / "benchmark_throughput.png"
    plt.figure(figsize=(8, 4))
    plt.bar(labels, rps, color=["#2f7d6d", "#7f5af0"])
    plt.ylabel("requests/sec")
    plt.title("Go vs Python collector throughput")
    plt.tight_layout()
    plt.savefig(throughput_path)
    plt.close()

    resource_path = output_dir / "benchmark_resources.png"
    x_positions = range(len(labels))
    width = 0.35
    plt.figure(figsize=(8, 4))
    plt.bar([x - width / 2 for x in x_positions], memory, width=width, label="RSS/Sys MB")
    plt.bar([x + width / 2 for x in x_positions], cpu, width=width, label="CPU %")
    plt.xticks(list(x_positions), labels)
    plt.title("Go vs Python collector resources")
    plt.legend()
    plt.tight_layout()
    plt.savefig(resource_path)
    plt.close()
    return [throughput_path, resource_path]


def write_report(results: list[BenchmarkResult], charts: list[Path], path: Path) -> None:
    fastest = max(results, key=lambda item: item.requests_per_second)
    rows = "\n".join(
        "| {collector} | {requests} | {elapsed:.2f} | {rps:.2f} | {memory:.2f} | {cpu:.2f} | {ok} |".format(
            collector=result.collector,
            requests=result.requests,
            elapsed=result.elapsed_ms,
            rps=result.requests_per_second,
            memory=result.memory_peak_mb,
            cpu=result.cpu_percent,
            ok=result.successful_status,
        )
        for result in results
    )
    chart_links = "\n".join(f"![{chart.stem}]({chart.name})" for chart in charts)
    path.write_text(
        "\n".join(
            [
                "# Отчёт по сравнению производительности Go vs Python",
                "",
                "Нагрузка одинаковая: локальный mock NASA endpoint, одинаковое число запросов и одинаковый уровень concurrency. Это исключает влияние внешнего интернета и лимитов NASA DEMO_KEY.",
                "",
                "| Collector | Requests | Elapsed ms | Requests/sec | Memory MB | CPU % | Successful |",
                "|---|---:|---:|---:|---:|---:|---:|",
                rows,
                "",
                f"Быстрейший сборщик по throughput: **{fastest.collector}**.",
                "",
                "## Графики",
                "",
                chart_links,
                "",
                "## Как обновить отчёт",
                "",
                "```bash",
                "cd src/python-analyzer",
                "python scripts/python_collector_benchmark.py --repeat 200 --concurrency 20",
                "```",
                "",
            ]
        ),
        encoding="utf-8",
    )


async def run(args: argparse.Namespace) -> list[BenchmarkResult]:
    runner, url = await start_mock_server()
    try:
        python_result = await run_python_benchmark(url, args.repeat, args.concurrency)
        go_result = await asyncio.to_thread(
            run_go_benchmark,
            url,
            args.repeat,
            args.concurrency,
            args.go_collector_dir,
        )
        return [go_result, python_result]
    finally:
        await runner.cleanup()


def parse_args() -> argparse.Namespace:
    root = Path(__file__).resolve().parents[3]
    parser = argparse.ArgumentParser(description="Compare Go and Python collectors")
    parser.add_argument("--repeat", type=int, default=200)
    parser.add_argument("--concurrency", type=int, default=20)
    parser.add_argument("--go-collector-dir", type=Path, default=root / "src" / "go-collector")
    parser.add_argument("--output-dir", type=Path, default=root / "docs")
    return parser.parse_args()


def main() -> None:
    args = parse_args()
    results = asyncio.run(run(args))
    csv_path = args.output_dir / "benchmark_results.csv"
    write_csv(results, csv_path)
    charts = write_charts(results, args.output_dir)
    report_path = args.output_dir / "performance_report.md"
    write_report(results, charts, report_path)
    print(f"benchmark_csv={csv_path}")
    print(f"benchmark_report={report_path}")
    for chart in charts:
        print(f"benchmark_plot={chart}")


if __name__ == "__main__":
    main()
