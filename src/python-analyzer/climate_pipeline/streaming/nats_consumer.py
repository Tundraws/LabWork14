from __future__ import annotations

import asyncio
import json
from collections import deque
from collections.abc import AsyncIterator
from datetime import UTC, datetime, timedelta

import nats

from climate_pipeline.services.schemas import ClimateWindow


class NATSWindowConsumer:
    """Reads real-time Go aggregates from NATS and validates message payloads."""

    def __init__(self, url: str, subject: str) -> None:
        self._url = url
        self._subject = subject

    async def stream(self) -> AsyncIterator[ClimateWindow]:
        client = await nats.connect(self._url)
        queue: asyncio.Queue[ClimateWindow] = asyncio.Queue()

        async def handler(message: object) -> None:
            data = json.loads(message.data.decode("utf-8"))
            await queue.put(ClimateWindow.model_validate(data))

        subscription = await client.subscribe(self._subject, cb=handler)
        try:
            while True:
                yield await queue.get()
        finally:
            await subscription.unsubscribe()
            await client.drain()


class SlidingWindowBuffer:
    """Keeps validated NATS aggregates in a time-based sliding window."""

    def __init__(self, size: timedelta) -> None:
        self._size = size
        self._items: deque[ClimateWindow] = deque()

    def add(self, item: ClimateWindow) -> list[ClimateWindow]:
        now = datetime.now(UTC)
        self._items.append(item)
        while self._items and self._items[0].window_end < now - self._size:
            self._items.popleft()
        return list(self._items)
