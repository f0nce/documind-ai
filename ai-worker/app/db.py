import asyncpg
import asyncio
from app.config import settings


pool: asyncpg.Pool | None = None


async def connect() -> asyncpg.Pool:
    global pool
    last_error: Exception | None = None
    for attempt in range(30):
        try:
            pool = await asyncpg.create_pool(settings.database_url, min_size=1, max_size=8)
            return pool
        except Exception as exc:
            last_error = exc
            await asyncio.sleep(min(2 + attempt, 10))
    raise RuntimeError("database connection retries exhausted") from last_error


def vector_literal(values: list[float]) -> str:
    if len(values) != settings.embedding_dimensions:
        raise ValueError(f"embedding dimension {len(values)} does not match configured {settings.embedding_dimensions}")
    return "[" + ",".join(f"{v:.8f}" for v in values) + "]"
