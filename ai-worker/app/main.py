from contextlib import asynccontextmanager
from fastapi import FastAPI
from pydantic import BaseModel, Field

from app import db
from app.config import settings
from app.embeddings.ollama_embeddings import OllamaEmbeddings
from app.embeddings.sentence_transformers_embeddings import SentenceTransformersEmbeddings
from app.llm.ollama_provider import OllamaProvider
from app.nats_client import start_consumer, stop_consumer
from app.processor import DocumentProcessor
from app.rag import RAGService


llm = OllamaProvider()
embeddings = SentenceTransformersEmbeddings() if settings.embeddings_provider == "sentence_transformers" else OllamaEmbeddings()
rag = RAGService(llm, embeddings)
processor = DocumentProcessor(llm, embeddings)


class SearchRequest(BaseModel):
    query: str
    workspace_ids: list[str] = Field(default_factory=list)


class AnswerRequest(BaseModel):
    document_id: str
    question: str


@asynccontextmanager
async def lifespan(app: FastAPI):
    if settings.llm_provider != "ollama":
        raise RuntimeError("LLM_PROVIDER must be ollama")
    if settings.embeddings_provider not in {"sentence_transformers", "ollama"}:
        raise RuntimeError("EMBEDDINGS_PROVIDER must be sentence_transformers or ollama")
    await db.connect()
    await start_consumer(processor)
    try:
        yield
    finally:
        await stop_consumer()
        if db.pool is not None:
            await db.pool.close()


app = FastAPI(title="DocuMind AI Worker", lifespan=lifespan)


@app.get("/health")
async def health():
    return {
        "status": "ok",
        "llm_provider": settings.llm_provider,
        "embeddings_provider": settings.embeddings_provider,
        "embedding_dimensions": settings.embedding_dimensions,
    }


@app.post("/rag/search")
async def search(request: SearchRequest):
    return {"results": await rag.search(request.query, workspace_ids=request.workspace_ids)}


@app.post("/rag/answer")
async def answer(request: AnswerRequest):
    return await rag.answer(request.document_id, request.question)
