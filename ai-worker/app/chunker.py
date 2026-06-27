def chunk_text(text: str, chunk_size: int = 1200, overlap: int = 180) -> list[dict]:
    clean = " ".join(text.split())
    chunks = []
    start = 0
    index = 0
    while start < len(clean):
        end = min(start + chunk_size, len(clean))
        content = clean[start:end]
        chunks.append({"index": index, "content": content, "page_number": None})
        if end == len(clean):
            break
        start = max(0, end - overlap)
        index += 1
    return chunks
