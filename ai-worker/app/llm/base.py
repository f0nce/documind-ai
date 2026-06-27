from abc import ABC, abstractmethod


class LLMProvider(ABC):
    @abstractmethod
    async def generate_answer(self, prompt: str) -> str:
        pass

    @abstractmethod
    async def generate_summary(self, text: str) -> str:
        pass
