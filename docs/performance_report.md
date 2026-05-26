# Отчёт по сравнению производительности Go vs Python

Нагрузка одинаковая: локальный mock NASA endpoint, одинаковое число запросов и одинаковый уровень concurrency. Это исключает влияние внешнего интернета и лимитов NASA DEMO_KEY.

| Collector | Requests | Elapsed ms | Requests/sec | Memory MB | CPU % | Successful |
|---|---:|---:|---:|---:|---:|---:|
| go-net-http | 200 | 44.02 | 4543.05 | 38.82 | 100.00 | 200 |
| python-asyncio-aiohttp | 200 | 39.60 | 5050.51 | 76.84 | 6.58 | 200 |

Быстрейший сборщик по throughput: **python-asyncio-aiohttp**.

## Графики

![benchmark_throughput](benchmark_throughput.png)
![benchmark_resources](benchmark_resources.png)

## Как обновить отчёт

```bash
cd src/python-analyzer
python scripts/python_collector_benchmark.py --repeat 200 --concurrency 20
```
