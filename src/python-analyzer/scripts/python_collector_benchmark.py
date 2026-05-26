from __future__ import annotations

import asyncio
import csv
from dataclasses import dataclass
from pathlib import Path
from time import perf_counter

import aiohttp
import matplotlib.pyplot as plt


@dataclass(frozen=True)
class BenchmarkResult:
    requests: int
    elapsed_ms: float
    requests_per_second: float


async def fetch(session: aiohttp.ClientSession, url: str) -> int:
    async with session.get(url) as response:
        await response.read()
        return response.status


async def run_benchmark(urls: list[str], repeat: int) -> BenchmarkResult:
    started = perf_counter()
    timeout = aiohttp.ClientTimeout(total=8)
    async with aiohttp.ClientSession(timeout=timeout) as session:
        tasks = [fetch(session, url) for _ in range(repeat) for url in urls]
        await asyncio.gather(*tasks, return_exceptions=True)
    elapsed_ms = (perf_counter() - started) * 1000
    total = repeat * len(urls)
    return BenchmarkResult(total, elapsed_ms, total / (elapsed_ms / 1000))


def main() -> None:
    urls = ["https://api.nasa.gov/planetary/earth/assets?lat=40&lon=-74&api_key=DEMO_KEY"]
    result = asyncio.run(run_benchmark(urls, repeat=20))
    output_dir = Path("data/benchmark")
    output_dir.mkdir(parents=True, exist_ok=True)
    csv_path = output_dir / "collector_benchmark.csv"
    with csv_path.open("w", newline="", encoding="utf-8") as file:
        writer = csv.DictWriter(file, fieldnames=["collector", "requests", "elapsed_ms", "rps"])
        writer.writeheader()
        writer.writerow(
            {
                "collector": "python-asyncio-aiohttp",
                "requests": result.requests,
                "elapsed_ms": round(result.elapsed_ms, 3),
                "rps": round(result.requests_per_second, 3),
            }
        )
    plt.figure(figsize=(6, 4))
    plt.bar(["python asyncio"], [result.requests_per_second])
    plt.ylabel("requests/sec")
    plt.title("Collector benchmark")
    plt.tight_layout()
    chart_path = output_dir / "collector_benchmark.png"
    plt.savefig(chart_path)
    plt.close()
    print(f"python_async_requests={result.requests}")
    print(f"python_async_elapsed_ms={result.elapsed_ms:.3f}")
    print(f"python_async_rps={result.requests_per_second:.3f}")
    print(f"benchmark_csv={csv_path}")
    print(f"benchmark_plot={chart_path}")


if __name__ == "__main__":
    main()
