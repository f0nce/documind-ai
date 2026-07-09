import json
import asyncio
import tempfile
from pathlib import Path
from minio import Minio

from app import db
from app.chunker import chunk_text
from app.config import settings
from app.document_parser import parse_document
from app.embeddings.base import EmbeddingsProvider
from app.llm.base import LLMProvider


class DocumentProcessor:
    def __init__(self, llm: LLMProvider, embeddings: EmbeddingsProvider) -> None:
        self.llm = llm
        self.embeddings = embeddings
        self.minio = Minio(
            settings.minio_endpoint,
            access_key=settings.minio_access_key,
            secret_key=settings.minio_secret_key,
            secure=settings.minio_use_ssl,
        )

    async def process_event(self, payload: bytes) -> None:
        event = json.loads(payload.decode("utf-8"))
        document_id = event["document_id"]
        try:
            await self._process(event)
        except Exception as exc:
            assert db.pool is not None
            async with db.pool.acquire() as conn:
                await conn.execute("UPDATE documents SET status='failed', updated_at=now() WHERE id=$1", document_id)
                await conn.execute(
                    "INSERT INTO activity_logs(workspace_id,user_id,action,metadata) VALUES($1,$2,'document.failed',jsonb_build_object('error',$3::text))",
                    event.get("workspace_id"),
                    event.get("user_id"),
                    str(exc),
                )
            raise

    async def _process(self, event: dict) -> None:
        assert db.pool is not None
        document_id = event["document_id"]
        with tempfile.TemporaryDirectory() as tempdir:
            local_path = str(Path(tempdir) / Path(event["storage_path"]).name)
            await asyncio.to_thread(self.minio.fget_object, settings.minio_bucket, event["storage_path"], local_path)
            text = await asyncio.to_thread(parse_document, local_path, event["file_type"])
        if not text.strip():
            raise ValueError("document contains no extractable text")
        chunks = chunk_text(text)
        vectors = await self.embeddings.embed_batch([chunk["content"] for chunk in chunks])
        summary = await self.llm.generate_summary(text)
        async with db.pool.acquire() as conn:
            async with conn.transaction():
                await conn.execute("DELETE FROM document_chunks WHERE document_id=$1", document_id)
                for chunk, vector in zip(chunks, vectors):
                    await conn.execute(
                        """INSERT INTO document_chunks(document_id,chunk_index,content,page_number,embedding)
                           VALUES($1,$2,$3,$4,$5::vector)""",
                        document_id,
                        chunk["index"],
                        chunk["content"],
                        chunk["page_number"],
                        db.vector_literal(vector),
                    )
                await conn.execute(
                    "UPDATE documents SET status='indexed', summary=$2, extracted_text=$3, updated_at=now() WHERE id=$1",
                    document_id,
                    summary,
                    text[:12000],
                )
                await conn.execute(
                    "INSERT INTO ai_requests(user_id,document_id,request_type,status) VALUES($1,$2,'document_processing','completed')",
                    event.get("user_id"),
                    document_id,
                )
                await conn.execute(
                    "INSERT INTO activity_logs(workspace_id,user_id,action,metadata) VALUES($1,$2,'document.indexed',jsonb_build_object('document_id',$3::text))",
                    event.get("workspace_id"),
                    event.get("user_id"),
                    document_id,
                )
