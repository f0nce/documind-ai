from pathlib import Path
from pypdf import PdfReader
from docx import Document


def parse_document(path: str, file_type: str) -> str:
    if file_type == "pdf":
        reader = PdfReader(path)
        pages = [page.extract_text() or "" for page in reader.pages]
        return "\n\n".join(f"[Page {idx + 1}]\n{text}" for idx, text in enumerate(pages))
    if file_type == "docx":
        doc = Document(path)
        return "\n".join(paragraph.text for paragraph in doc.paragraphs)
    return Path(path).read_text(encoding="utf-8", errors="ignore")
