from __future__ import annotations

from pathlib import Path

import httpx


class ArrowHTTPClient:
    """Downloads Arrow RecordBatch stream from the Go collector endpoint."""

    def __init__(self, base_url: str, timeout_seconds: float = 8.0) -> None:
        self._base_url = base_url.rstrip("/")
        self._timeout = timeout_seconds

    async def download(self, output_path: Path) -> Path:
        output_path.parent.mkdir(parents=True, exist_ok=True)
        async with httpx.AsyncClient(timeout=self._timeout) as client:
            response = await client.get(f"{self._base_url}/arrow")
            response.raise_for_status()
            output_path.write_bytes(response.content)
        return output_path
