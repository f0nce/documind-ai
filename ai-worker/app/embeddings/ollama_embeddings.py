import httpx
from app.config import settings
from app.embeddings.base import EmbeddingsProvider


class OllamaEmbeddings(EmbeddingsProvider):
    def __init__(self) -> None:
        self.base_url = settings.ollama_base_url.rstrip("/")
        self.model = settings.ollama_embedding_model

    async def embed_text(self, text: str) -> list[float]:
        async with httpx.AsyncClient(timeout=120) as client:
            response = await client.post(f"{self.base_url}/api/embed", json={"model": self.model, "input": text})
            response.raise_for_status()
            data = response.json()
            if "embeddings" in data:
                return data["embeddings"][0]
            return data["embedding"]

    async def embed_batch(self, texts: list[str]) -> list[list[float]]:
        async with httpx.AsyncClient(timeout=180) as client:
            response = await client.post(f"{self.base_url}/api/embed", json={"model": self.model, "input": texts})
            response.raise_for_status()
            data = response.json()
            return data.get("embeddings", [])
