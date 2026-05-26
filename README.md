# Лабораторная работа №14

**Студент:** Гуляев Евгений  
**Группа:** 221331  
**Вариант:** 25  
**Тип варианта:** повышенная сложность  
**Тема:** Анализ климатических изменений с использованием NASA Earth Observatory API

## Описание программы

Проект реализует production-like конвейер обработки климатических данных:

`Go-сборщик -> etcd shard coordination -> tumbling windows -> NATS/Apache Arrow -> Python Polars -> Parquet -> DuckDB -> API/dashboard/графики`

Go-сервис параллельно собирает климатические наблюдения по географическим шардам, координирует распределение работы через etcd, выполняет оконную агрегацию и публикует агрегаты в NATS. Для аналитической передачи доступен Apache Arrow RecordBatch stream через endpoint `/arrow` и файловый Arrow IPC export. Python-сервис скачивает/читает Arrow, валидирует данные через optional Rust/PyO3 adapter с Pydantic fallback, очищает их в Polars, сохраняет Parquet, выполняет SQL-анализ в DuckDB и предоставляет HTTP API для дашборда.

Если NASA API или инфраструктура временно недоступны, сборщик использует deterministic fallback-данные и memory-реализации координатора/публикатора. Это позволяет запускать и тестировать лабораторную без внешних секретов.

## Технологии

- Go 1.22: сборщик, goroutines, context, graceful shutdown, structured logging, health/metrics endpoints.
- etcd: распределение шардов между экземплярами сборщика.
- NATS: потоковая передача оконных агрегатов.
- Apache Arrow IPC: RecordBatch stream и файловая передача агрегатов.
- Python 3.12: Polars, DuckDB, FastAPI, Streamlit, Matplotlib, Pydantic, OpenTelemetry.
- Rust 2021 + PyO3: validation library.
- Docker Compose: локальная инфраструктура.
- Kubernetes: Deployment и HPA для автоскалирования collector.
- pytest, go test, cargo test, GitHub Actions.

## Структура

```text
src/
  go-collector/       Go-сборщик и оконная агрегация
  python-analyzer/    Python API, анализ, визуализация, benchmark
  rust-validator/     Rust/PyO3 validation library
tests/
  go/                 структурные проверки Go-проекта
  python/             unit tests Python-слоя
deploy/k8s/           Kubernetes Deployment, ConfigMap, HPA
```

## Сборка

Скопируйте пример окружения:

```bash
cp .env.example .env
```

Сборка и запуск всей инфраструктуры:

```bash
docker compose up --build
```

Локальная проверка без Docker:

```bash
make test
```

Отдельные проверки:

```bash
cd src/go-collector && go test ./...
cd src/python-analyzer && python -m pip install ".[test]"
python -m pytest
cd src/rust-validator && cargo test
```

## Запуск

Go-сборщик:

```bash
cd src/go-collector
go run ./cmd/collector
```

Python API:

```bash
cd src/python-analyzer
uvicorn climate_pipeline.api.app:app --host 0.0.0.0 --port 8000
```

Анализ Arrow -> Parquet -> DuckDB -> графики:

```bash
cd src/python-analyzer
python scripts/analyze.py
```

Streamlit dashboard с автообновлением:

```bash
cd src/python-analyzer
streamlit run scripts/dashboard.py
```

Benchmark Python asyncio-сборщика:

```bash
cd src/python-analyzer
python scripts/python_collector_benchmark.py
```

Скрипт запускает локальный mock NASA endpoint, измеряет Go и Python при одинаковых `repeat`/`concurrency`, затем сохраняет:

- `docs/benchmark_results.csv` — таблица скорости, памяти, CPU и успешных запросов;
- `docs/performance_report.md` — отчёт Go vs Python;
- `docs/benchmark_throughput.png` — сравнительный график throughput;
- `docs/benchmark_resources.png` — сравнительный график памяти и CPU.

## Примеры API

Health collector:

```bash
curl http://localhost:8080/healthz
```

Метрики collector:

```bash
curl http://localhost:8080/metrics
```

Apache Arrow stream:

```bash
curl http://localhost:8080/arrow --output data/climate_windows.arrow
```

Health Python API:

```bash
curl http://localhost:8000/healthz
```

Сводка анализа:

```bash
curl http://localhost:8000/summary
```

## Повышенная сложность

В проекте реализованы пункты повышенной сложности:

- распределённый Go-сборщик с координацией через etcd;
- tumbling window агрегация в Go до передачи в Python;
- Apache Arrow RecordBatch stream через `/arrow` и Python `ArrowHTTPClient`;
- Rust/PyO3 библиотека валидации, встроенная в Python через optional adapter;
- Dockerfile для каждого сервиса и Kubernetes HPA;
- сравнение производительности Go vs Python с одинаковой нагрузкой, CPU/RSS, CSV, Markdown-отчётом и графиками в `docs/`;
- NATS streaming между Go и Python;
- sliding-window buffer для потоковых агрегатов;
- FastAPI/Streamlit dashboard с автообновлением актуальной аналитики.

## Kubernetes

Пример применения манифестов:

```bash
kubectl apply -f deploy/k8s/configmap.yaml
kubectl apply -f deploy/k8s/collector.yaml
kubectl get hpa climate-go-collector-hpa
```

HPA масштабирует сборщик по CPU. В compose дополнительно открыт monitoring endpoint NATS `:8222`, который можно использовать для настройки queue-length-based autoscaling через KEDA/Prometheus Adapter.
