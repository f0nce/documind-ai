import nats
import asyncio
from nats.js.api import ConsumerConfig
from app.config import settings
from app.processor import DocumentProcessor


connection = None
subscription = None


async def start_consumer(processor: DocumentProcessor) -> None:
    global connection, subscription
    last_error = None
    for attempt in range(30):
        try:
            connection = await nats.connect(settings.nats_url, max_reconnect_attempts=-1)
            break
        except Exception as exc:
            last_error = exc
            await asyncio.sleep(min(2 + attempt, 10))
    if connection is None:
        raise RuntimeError("NATS connection retries exhausted") from last_error

    js = connection.jetstream()
    try:
        await js.stream_info("DOCUMENTS")
    except Exception:
        await js.add_stream(name="DOCUMENTS", subjects=["document.uploaded"])

    async def handler(msg):
        try:
            await processor.process_event(msg.data)
            await msg.ack()
        except Exception:
            if msg.metadata and msg.metadata.num_delivered >= 5:
                await msg.ack()
            else:
                await msg.nak(delay=30)

    subscription = await js.subscribe(
        "document.uploaded",
        durable="documind-ai-worker",
        cb=handler,
        manual_ack=True,
        config=ConsumerConfig(ack_wait=300),
    )


async def stop_consumer() -> None:
    global connection, subscription
    if subscription is not None:
        await subscription.unsubscribe()
        subscription = None
    if connection is not None:
        await connection.drain()
        connection = None
