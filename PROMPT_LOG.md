# PROMPT_LOG

## AI-инструменты

- Codex GPT-5 в роли senior software engineer, архитектора и code reviewer.

## Исходный промпт

Пользователь попросил выполнить лабораторную работу №14 по теме «Разработка конвейеров обработки данных на Python и Go», вариант 25: «Анализ климатических изменений | NASA Earth Observatory API | повышенная сложность». Дополнительно были заданы требования преподавателя: исходный код в `src/`, тесты в `tests/`, README, PROMPT_LOG, docker-compose, чистая архитектура, SOLID, graceful shutdown, observability, частые Conventional Commits, Go/Python/Rust/Docker/Kubernetes требования.

## Что сгенерировано

- Go-сборщик в `src/go-collector`: thin `main()`, app layer, централизованная конфигурация, NASA client с fallback-данными, etcd coordinator, NATS publisher, tumbling window aggregation, Arrow IPC writer, Arrow stream endpoint `/arrow`, health/metrics endpoints, graceful shutdown.
- Python-анализатор в `src/python-analyzer`: Pydantic schemas, Polars cleaning, Parquet export, DuckDB SQL analytics, FastAPI app factory, Streamlit dashboard с автообновлением, asyncio/aiohttp benchmark collector, CSV/PNG benchmark artifacts, Arrow HTTP client, optional Rust/PyO3 validation adapter, NATS sliding-window buffer, OpenTelemetry provider initialization.
- Rust-библиотека в `src/rust-validator`: валидация диапазонов latitude/longitude/temperature/cloud score, PyO3 binding, unit tests.
- Инфраструктура: `.gitignore`, `.env.example`, `docker-compose.yml`, Dockerfile для Go и Python сервисов, Kubernetes Deployment + HPA, GitHub Actions CI, Makefile.
- Тесты: Python unit tests для validation/analysis/API, Go unit tests для оконной агрегации и валидации, Go structural tests, Rust unit tests.

## Проблемы и исправления

Что сгенерировал ИИ: NASA client для Earth API.  
Проблема: NASA Earth endpoint не отдаёт готовую температуру, а лабораторная требует климатическую аналитику.  
Как исправлено: добавлена контролируемая модель fallback-наблюдений на основе координат, сезона и тренда, чтобы проект работал без секретного API ключа и оставался в предметной области.

Что сгенерировал ИИ: etcd и NATS как обязательные внешние сервисы.  
Проблема: unit tests и локальный запуск не должны падать без инфраструктуры.  
Как исправлено: добавлена graceful degradation на memory coordinator/publisher.

Что сгенерировал ИИ: Docker healthcheck для минимального образа.  
Проблема: в distroless image нет curl/wget.  
Как исправлено: в Go-бинарь добавлен режим `--healthcheck`, который проверяет локальный `/healthz`.

Что сгенерировал ИИ: Polars парсинг ISO datetime без timezone.  
Проблема: `python -m pytest` упал на timezone-aware строках, потому что новые версии Polars требуют явную зону.  
Как исправлено: `window_start` и `window_end` парсятся с `time_zone="UTC"`.

Что сгенерировал ИИ: compose с обязательным `.env`.  
Проблема: `docker compose config` падал, если пользователь ещё не скопировал `.env.example`.  
Как исправлено: `.env` подключён как optional env file, а `.env.example` остаётся документированным шаблоном, не production env file.

Что сгенерировал ИИ: односторонний Python benchmark.  
Проблема: Telegram code-review бот не принял лабораторную, потому что не было явного измерения Go-сборщика, общего Go vs Python графика и полноценного отчёта по скорости, памяти и CPU.  
Как исправлено: добавлен Go benchmark mode `go run ./cmd/collector --benchmark`, общий benchmark runner в `scripts/python_collector_benchmark.py`, локальный mock NASA endpoint для одинаковой нагрузки, CSV `docs/benchmark_results.csv`, отчёт `docs/performance_report.md` и графики `docs/benchmark_throughput.png`, `docs/benchmark_resources.png`.

## Runtime issues

- `go mod tidy` сначала упал из-за сетевого timeout при скачивании `golang.org/x/crypto`; после разрешения сетевого доступа зависимости скачались и появился `go.sum`.
- `python -m pytest` сначала нашёл ошибку timezone parsing в Polars; после исправления 10 Python/структурных тестов прошли.

## Улучшения после генерации

- Добавлены таймауты HTTP server и HTTP client.
- Добавлены structured logs.
- Добавлены health и Prometheus-style metrics endpoints.
- Добавлен Arrow stream endpoint `/arrow`, а не только файловая запись IPC.
- Добавлен optional Rust validator adapter в Python-анализатор.
- Добавлено автообновление Streamlit dashboard.
- Добавлен воспроизводимый отчёт Go vs Python по throughput, памяти и CPU.
- Исправлены замечания review: стабильная сортировка etcd workers, проверка нулевого окна, простой `w.Write` для Arrow endpoint, порядок `st.set_page_config`.
- Добавлен Docker Compose с named volumes/networks и healthchecks.
- Добавлен Kubernetes HPA вместо ручного `--scale`.
- Добавлена CI-проверка Go/Python/Rust.
- README написан на русском и содержит все поля, требуемые преподавателем.
