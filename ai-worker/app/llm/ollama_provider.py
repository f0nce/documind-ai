import httpx
from app.config import settings
from app.llm.base import LLMProvider


SUMMARY_PROMPT = """Summarize the following document in a clear and structured way.

Return:
1. Short summary
2. Key points
3. Important dates or numbers
4. Possible action items

Document text:
{text}
"""


class OllamaProvider(LLMProvider):
    def __init__(self) -> None:
        self.base_url = settings.ollama_base_url.rstrip("/")
        self.model = settings.ollama_chat_model

    async def _generate(self, prompt: str) -> str:
        async with httpx.AsyncClient(timeout=180) as client:
            response = await client.post(
                f"{self.base_url}/api/generate",
                json={"model": self.model, "prompt": prompt, "stream": False},
            )
            response.raise_for_status()
            return response.json().get("response", "").strip()

    async def generate_answer(self, prompt: str) -> str:
        return await self._generate(prompt)

    async def generate_summary(self, text: str) -> str:
        return await self._generate(SUMMARY_PROMPT.format(text=text[:12000]))
