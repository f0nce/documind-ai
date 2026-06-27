import asyncio
from sentence_transformers import SentenceTransformer
from app.config import settings
from app.embeddings.base import EmbeddingsProvider


class SentenceTransformersEmbeddings(EmbeddingsProvider):
    def __init__(self) -> None:
        self.model = None

    def _model(self) -> SentenceTransformer:
        if self.model is None:
            self.model = SentenceTransformer(settings.sentence_transformers_model)
        return self.model

    async def embed_text(self, text: str) -> list[float]:
        return (await self.embed_batch([text]))[0]

    async def embed_batch(self, texts: list[str]) -> list[list[float]]:
        vectors = await asyncio.to_thread(self._model().encode, texts, normalize_embeddings=True)
        return [vector.astype(float).tolist() for vector in vectors]
