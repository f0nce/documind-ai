from app import db
from app.llm.base import LLMProvider
from app.embeddings.base import EmbeddingsProvider


QA_PROMPT = """You are an AI assistant that answers questions only using the provided document context.

Rules:
- Answer only from the provided context.
- If the answer is not in the context, say: "I could not find this information in the document."
- Be clear and concise.
- Include source references when available.

Context:
{context}

Question:
{question}

Answer:
"""


class RAGService:
    def __init__(self, llm: LLMProvider, embeddings: EmbeddingsProvider) -> None:
        self.llm = llm
        self.embeddings = embeddings

    async def search(
        self,
        query: str,
        document_id: str | None = None,
        workspace_ids: list[str] | None = None,
        limit: int = 6,
    ) -> list[dict]:
        assert db.pool is not None
        vector = db.vector_literal(await self.embeddings.embed_text(query))
        if document_id:
            rows = await db.pool.fetch(
                """SELECT dc.document_id,d.title,dc.chunk_index,dc.content,dc.page_number,1 - (dc.embedding <=> $1::vector) AS score
                   FROM document_chunks dc JOIN documents d ON d.id=dc.document_id
                   WHERE dc.document_id=$2 AND d.status='indexed'
                   ORDER BY dc.embedding <=> $1::vector LIMIT $3""",
                vector,
                document_id,
                limit,
            )
        else:
            if not workspace_ids:
                return []
            rows = await db.pool.fetch(
                """SELECT dc.document_id,d.title,dc.chunk_index,dc.content,dc.page_number,1 - (dc.embedding <=> $1::vector) AS score
                   FROM document_chunks dc JOIN documents d ON d.id=dc.document_id
                   WHERE d.workspace_id = ANY($2::uuid[]) AND d.status='indexed'
                   ORDER BY dc.embedding <=> $1::vector LIMIT $3""",
                vector,
                workspace_ids,
                limit,
            )
        return [dict(row) for row in rows]

    async def answer(self, document_id: str, question: str) -> dict:
        chunks = await self.search(question, document_id=document_id, limit=5)
        if not chunks:
            return {
                "answer": "I could not find this information in the document.",
                "sources": [],
            }
        context = "\n\n".join(
            f"Source chunk {item['chunk_index']} page {item['page_number'] or 'unknown'}:\n{item['content']}"
            for item in chunks
        )
        answer = await self.llm.generate_answer(QA_PROMPT.format(context=context, question=question))
        return {
            "answer": answer,
            "sources": [
                {
                    "document_id": item["document_id"],
                    "title": item["title"],
                    "chunk_index": item["chunk_index"],
                    "page_number": item["page_number"],
                    "score": float(item["score"]),
                }
                for item in chunks
            ],
        }
