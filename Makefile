.PHONY: test test-go test-python test-rust compose-up compose-down analyze

test: test-go test-python test-rust

test-go:
	cd src/go-collector && go test ./...

test-python:
	python -m pytest

test-rust:
	cd src/rust-validator && cargo test

compose-up:
	docker compose up --build

compose-down:
	docker compose down

analyze:
	cd src/python-analyzer && python scripts/analyze.py
