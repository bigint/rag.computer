from __future__ import annotations

from collections.abc import AsyncGenerator, Awaitable, Callable
from typing import Any, TypeVar

T = TypeVar("T")


def page_params(
    *,
    limit: int | None = None,
    offset: int | None = None,
    cursor: str | None = None,
    include_total: bool | None = None,
) -> dict[str, str]:
    params: dict[str, str] = {}
    if limit is not None:
        params["limit"] = str(limit)
    if offset is not None:
        params["offset"] = str(offset)
    if cursor is not None:
        params["cursor"] = cursor
    if include_total is not None:
        params["include_total"] = "true" if include_total else "false"
    return params


def window_params(window_days: int | None) -> dict[str, str]:
    return {} if window_days is None else {"window_days": str(window_days)}


async def paginate(
    page_size: int,
    fetch_page: Callable[..., Awaitable[Any]],
    items_key: str,
) -> AsyncGenerator[Any, None]:
    cursor: str | None = None
    offset = 0
    while True:
        if cursor is None:
            page = await fetch_page(offset=offset)
        else:
            page = await fetch_page(cursor=cursor)
        items = page[items_key]
        for item in items:
            yield item
        next_cursor = page.get("next_cursor")
        if next_cursor:
            cursor = next_cursor
            continue
        if cursor is not None or len(items) < page_size:
            return
        offset += len(items)
