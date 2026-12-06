"""Lightweight RAG: document chunking, BM25 retrieval and optional embedding.

No heavy vector database or training dependency is used.  Chunks keep their
stable ``source_id`` and ``chunk_id``; retrieval returns Top-5 by default and
every answer citation points at one of those IDs.  If embedding configuration
is present, retrieval becomes a hybrid BM25 + cosine re-rank; any embedding
failure silently falls back to BM25.
"""

from __future__ import annotations

import math
import re
import threading
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Iterable, Mapping, Sequence

DEFAULT_KNOWLEDGE_DIR = Path(__file__).resolve().parent.parent / "knowledge"
DEFAULT_CHUNK_SIZE = 320
DEFAULT_OVERLAP = 64
MAX_TOP_K = 5
MIN_QUERY_COVERAGE = 0.20
# Seeded knowledge is deliberately small, but the loader is bounded so a
# misconfigured directory (or an operator dropping a huge corpus into the
# 256 MB AI container) cannot be read into memory without limit.  Documents
# are still processed one file at a time; the limits cap the aggregate.
MAX_KNOWLEDGE_DOCUMENTS = 2_000
MAX_KNOWLEDGE_TOTAL_BYTES = 16_000_000
MAX_KNOWLEDGE_DOCUMENT_BYTES = 2_000_000

_ASCII_WORD = re.compile(r"[a-z0-9_]+")
_CJK_RUN = re.compile(r"[\u4e00-\u9fff]+")
_SENTENCE_BOUNDARY = re.compile(r"(?<=[。！？!?；;.\n])")


def split_text(
    text: str,
    chunk_size: int = DEFAULT_CHUNK_SIZE,
    overlap: int = DEFAULT_OVERLAP,
) -> list[str]:
    """Split text into overlapping chunks bounded by ``chunk_size``."""
    normalized = re.sub(r"\r\n?", "\n", str(text or "")).strip()
    if not normalized:
        return []
    if len(normalized) <= chunk_size:
        return [normalized]
    chunk_size = max(40, int(chunk_size))
    overlap = max(0, min(int(overlap), chunk_size // 2))

    sentences = [part for part in _SENTENCE_BOUNDARY.split(normalized) if part]
    if len(sentences) == 1 and len(sentences[0]) > chunk_size:
        sentences = [
            sentences[0][index : index + chunk_size]
            for index in range(0, len(sentences[0]), chunk_size)
        ]

    chunks: list[str] = []
    buffer = ""
    for sentence in sentences:
        if len(sentence) > chunk_size:
            if buffer:
                chunks.append(buffer.strip())
                buffer = buffer[-overlap:] if overlap else ""
            for index in range(0, len(sentence), max(1, chunk_size - overlap)):
                piece = sentence[index : index + chunk_size]
                if piece.strip():
                    chunks.append(piece.strip())
            buffer = chunks[-1][-overlap:] if chunks and overlap else ""
            continue
        if buffer and len(buffer) + len(sentence) > chunk_size:
            chunks.append(buffer.strip())
            buffer = buffer[-overlap:] if overlap else ""
            # The overlap tail alone can still be too long for this sentence;
            # drop it rather than emit a chunk above chunk_size.
            if len(buffer) + len(sentence) > chunk_size:
                buffer = ""
        buffer += sentence
    if buffer.strip():
        chunks.append(buffer.strip())
    return [chunk for chunk in chunks if chunk]


def tokenize(text: str) -> list[str]:
    """Tokenize mixed Chinese/English text for BM25.

    Chinese runs produce both unigrams and bigrams, giving useful recall for
    two-character domain terms (轴承, 密封, 振动) without an external
    segmenter.  ASCII words are lower-cased.
    """
    value = str(text or "").lower()
    tokens = _ASCII_WORD.findall(value)
    for run in _CJK_RUN.findall(value):
        # Bigrams give precision for multi-character terms.  Adding every
        # unigram would match most Chinese sentences on common characters
        # ("的", "问", "题"), destroying BM25 precision.
        tokens.extend(run[index : index + 2] for index in range(len(run) - 1))
        if len(run) <= 2:
            tokens.extend(run)
    return tokens


@dataclass
class Chunk:
    chunk_id: str
    source_id: str
    title: str
    text: str
    knowledge_base_id: str = "default"
    ordinal: int = 0
    metadata: dict[str, Any] = field(default_factory=dict)


@dataclass
class RetrievedChunk:
    chunk: Chunk
    score: float


class BM25Index:
    """Small in-memory BM25 (k1=1.5, b=0.75) implementation."""

    def __init__(self, chunks: Sequence[Chunk]) -> None:
        self.chunks = list(chunks)
        self.term_frequencies: list[dict[str, int]] = []
        self.lengths: list[int] = []
        document_frequency: dict[str, int] = {}
        for chunk in self.chunks:
            tokens = tokenize(chunk.text)
            frequencies: dict[str, int] = {}
            for token in tokens:
                frequencies[token] = frequencies.get(token, 0) + 1
            self.term_frequencies.append(frequencies)
            self.lengths.append(len(tokens))
            for token in frequencies:
                document_frequency[token] = document_frequency.get(token, 0) + 1
        self.total = len(self.chunks)
        self.average_length = (
            sum(self.lengths) / self.total if self.total else 0.0
        )
        self.idf = {
            token: math.log(
                1.0 + (self.total - frequency + 0.5) / (frequency + 0.5)
            )
            for token, frequency in document_frequency.items()
        }

    def score(self, query_tokens: Sequence[str], index: int) -> float:
        if not query_tokens or self.total == 0:
            return 0.0
        frequencies = self.term_frequencies[index]
        length = self.lengths[index]
        average = self.average_length or 1.0
        score = 0.0
        for token in query_tokens:
            frequency = frequencies.get(token, 0)
            if not frequency:
                continue
            idf = self.idf.get(token, 0.0)
            denominator = frequency + 1.5 * (1.0 - 0.75 + 0.75 * length / average)
            score += idf * frequency * 2.5 / denominator
        return score

    def search(self, query: str, limit: int = MAX_TOP_K) -> list[tuple[int, float]]:
        query_tokens = tokenize(query)
        if not query_tokens:
            return []
        scored = [
            (index, self.score(query_tokens, index))
            for index in range(self.total)
        ]
        scored = [(index, score) for index, score in scored if score > 0]
        scored.sort(key=lambda item: item[1], reverse=True)
        return scored[: max(1, int(limit))]


def parse_frontmatter(text: str) -> tuple[dict[str, str], str]:
    """Parse a tiny YAML-like ``---`` key/value header (no PyYAML needed)."""
    normalized = str(text or "").lstrip("\ufeff")
    if not normalized.startswith("---"):
        return {}, normalized
    lines = normalized.splitlines()
    metadata: dict[str, str] = {}
    end = None
    for index in range(1, len(lines)):
        line = lines[index].strip()
        if line == "---":
            end = index
            break
        if ":" in line and not line.startswith("#"):
            key, value = line.split(":", 1)
            metadata[key.strip()] = value.strip().strip('"').strip("'")
    if end is None:
        return {}, normalized
    return metadata, "\n".join(lines[end + 1 :]).strip()


def load_directory(
    path: str | Path,
    *,
    max_documents: int = MAX_KNOWLEDGE_DOCUMENTS,
    max_total_bytes: int = MAX_KNOWLEDGE_TOTAL_BYTES,
    max_document_bytes: int = MAX_KNOWLEDGE_DOCUMENT_BYTES,
) -> list[dict[str, Any]]:
    """Load ``.md`` / ``.txt`` documents with optional frontmatter.

    Files are read one at a time and the aggregate is bounded by
    ``max_documents`` / ``max_total_bytes``; a single oversized document is
    skipped by ``max_document_bytes``.  This keeps the in-memory BM25 index
    compatible with the P2 AI container limit while preserving the seeded
    knowledge corpus.
    """
    root = Path(path)
    if not root.exists() or not root.is_dir():
        return []
    documents: list[dict[str, Any]] = []
    total_bytes = 0
    document_limit = max(0, int(max_documents))
    total_limit = max(0, int(max_total_bytes))
    single_limit = max(0, int(max_document_bytes))
    for file_path in sorted(root.rglob("*")):
        if len(documents) >= document_limit:
            break
        if not file_path.is_file() or file_path.suffix.lower() not in {".md", ".txt"}:
            continue
        try:
            size = file_path.stat().st_size
        except OSError:
            continue
        if size > single_limit:
            continue
        if total_bytes + size > total_limit:
            break
        try:
            raw = file_path.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            continue
        # Re-check after reading: a file may have grown between stat/read.
        encoded_size = len(raw.encode("utf-8"))
        if encoded_size > single_limit:
            continue
        if total_bytes + encoded_size > total_limit:
            break
        total_bytes += encoded_size
        metadata, body = parse_frontmatter(raw)
        if not body.strip():
            continue
        source_id = (
            metadata.get("sourceId")
            or metadata.get("source_id")
            or metadata.get("id")
            or file_path.stem
        )
        title = metadata.get("title") or ""
        if not title:
            match = re.search(r"^#\s+(.+)$", body, flags=re.MULTILINE)
            title = match.group(1).strip() if match else file_path.stem
        knowledge_base_id = (
            metadata.get("knowledgeBaseId")
            or metadata.get("knowledge_base_id")
            or (
                file_path.parent.name
                if file_path.parent != root
                else "default"
            )
        )
        documents.append(
            {
                "source_id": source_id,
                "title": title,
                "text": body,
                "knowledge_base_id": knowledge_base_id,
                "metadata": metadata,
            }
        )
    return documents


class OpenAIEmbeddingClient:
    """Optional OpenAI-compatible embeddings client (httpx imported lazily)."""

    def __init__(
        self,
        base_url: str,
        api_key: str,
        model: str,
        timeout_seconds: float = 10.0,
    ) -> None:
        self.base_url = (base_url or "").rstrip("/")
        self.api_key = api_key or ""
        self.model = model or ""
        self.timeout_seconds = float(timeout_seconds or 10.0)
        self.last_error: str | None = None

    @property
    def configured(self) -> bool:
        return bool(self.base_url and self.api_key and self.model)

    def _url(self) -> str:
        if self.base_url.endswith("/embeddings"):
            return self.base_url
        if self.base_url.endswith("/v1"):
            return f"{self.base_url}/embeddings"
        return f"{self.base_url}/v1/embeddings"

    def embed(self, texts: Sequence[str]) -> list[list[float]] | None:
        if not self.configured or not texts:
            return None
        try:
            import httpx  # local import keeps the BM25 path dependency-free

            with httpx.Client(timeout=self.timeout_seconds) as client:
                response = client.post(
                    self._url(),
                    headers={
                        "Authorization": f"Bearer {self.api_key}",
                        "Content-Type": "application/json",
                    },
                    json={"model": self.model, "input": list(texts)},
                )
                response.raise_for_status()
                payload = response.json()
            data = payload.get("data")
            if not isinstance(data, list):
                raise ValueError("embedding response missing data")
            vectors = [item.get("embedding") for item in data]
            if len(vectors) != len(texts) or not all(
                isinstance(vector, list) for vector in vectors
            ):
                raise ValueError("embedding response shape mismatch")
            return [[float(value) for value in vector] for vector in vectors]
        except Exception as exc:  # noqa: BLE001 - optional capability
            self.last_error = type(exc).__name__
            return None


def _cosine(left: Sequence[float], right: Sequence[float]) -> float:
    if not left or not right or len(left) != len(right):
        return 0.0
    dot = sum(a * b for a, b in zip(left, right))
    left_norm = math.sqrt(sum(a * a for a in left))
    right_norm = math.sqrt(sum(b * b for b in right))
    if left_norm == 0 or right_norm == 0:
        return 0.0
    return dot / (left_norm * right_norm)


class KnowledgeBase:
    """In-memory knowledge base supporting multi-select and Top-5 retrieval."""

    def __init__(self, embedding_client: OpenAIEmbeddingClient | None = None) -> None:
        self._chunks: list[Chunk] = []
        self._lock = threading.RLock()
        self.embedding_client = embedding_client
        self._embeddings: dict[str, list[float]] = {}
        self._embedding_disabled = False

    def set_embedding_client(
        self, embedding_client: OpenAIEmbeddingClient | None
    ) -> None:
        with self._lock:
            self.embedding_client = embedding_client
            self._embeddings = {}
            self._embedding_disabled = False

    @property
    def chunks(self) -> list[Chunk]:
        with self._lock:
            return list(self._chunks)

    def clone(self) -> "KnowledgeBase":
        with self._lock:
            cloned = KnowledgeBase(self.embedding_client)
            cloned._chunks = list(self._chunks)
            cloned._embeddings = dict(self._embeddings)
            cloned._embedding_disabled = self._embedding_disabled
            return cloned

    def add_document(
        self,
        source_id: str,
        text: str,
        title: str = "",
        knowledge_base_id: str = "default",
        metadata: Mapping[str, Any] | None = None,
    ) -> list[Chunk]:
        source_id = str(source_id or "").strip()
        if not source_id:
            raise ValueError("source_id must not be empty")
        body = str(text or "").strip()
        if not body:
            return []
        with self._lock:
            # Re-adding the same source is an idempotent replacement.
            self._chunks = [
                chunk for chunk in self._chunks if chunk.source_id != source_id
            ]
            created: list[Chunk] = []
            for ordinal, piece in enumerate(split_text(body)):
                chunk = Chunk(
                    chunk_id=f"{source_id}#{ordinal + 1}",
                    source_id=source_id,
                    title=title or source_id,
                    text=piece,
                    knowledge_base_id=knowledge_base_id or "default",
                    ordinal=ordinal,
                    metadata=dict(metadata or {}),
                )
                created.append(chunk)
                self._chunks.append(chunk)
                self._embeddings.pop(chunk.chunk_id, None)
            return created

    def add_documents(self, documents: Iterable[Mapping[str, Any]]) -> int:
        count = 0
        for document in documents:
            created = self.add_document(
                source_id=str(
                    document.get("source_id")
                    or document.get("sourceId")
                    or document.get("id")
                    or ""
                ),
                text=str(
                    document.get("text")
                    or document.get("content")
                    or document.get("body")
                    or ""
                ),
                title=str(document.get("title") or ""),
                knowledge_base_id=str(
                    document.get("knowledge_base_id")
                    or document.get("knowledgeBaseId")
                    or "default"
                ),
                metadata=document.get("metadata") or {},
            )
            count += len(created)
        return count

    def remove_source(self, source_id: str) -> int:
        with self._lock:
            before = len(self._chunks)
            self._chunks = [
                chunk for chunk in self._chunks if chunk.source_id != source_id
            ]
            return before - len(self._chunks)

    def clear(self) -> None:
        with self._lock:
            self._chunks = []
            self._embeddings = {}

    def list_bases(self) -> list[dict[str, Any]]:
        with self._lock:
            grouped: dict[str, dict[str, Any]] = {}
            sources: dict[str, set[str]] = {}
            for chunk in self._chunks:
                entry = grouped.setdefault(
                    chunk.knowledge_base_id,
                    {
                        "id": chunk.knowledge_base_id,
                        "title": chunk.knowledge_base_id,
                        "documentCount": 0,
                        "chunkCount": 0,
                    },
                )
                entry["chunkCount"] += 1
                sources.setdefault(chunk.knowledge_base_id, set()).add(
                    chunk.source_id
                )
            for base_id, source_ids in sources.items():
                grouped[base_id]["documentCount"] = len(source_ids)
            return list(grouped.values())

    def stats(self) -> dict[str, int]:
        with self._lock:
            return {
                "documents": len({chunk.source_id for chunk in self._chunks}),
                "chunks": len(self._chunks),
                "bases": len({chunk.knowledge_base_id for chunk in self._chunks}),
            }

    def _filtered(self, knowledge_base_ids: Sequence[str] | None) -> list[Chunk]:
        if not knowledge_base_ids:
            return list(self._chunks)
        allowed = {str(item) for item in knowledge_base_ids if str(item)}
        return [
            chunk
            for chunk in self._chunks
            if chunk.knowledge_base_id in allowed
        ]

    def _embed(self, texts: Sequence[str]) -> list[list[float]] | None:
        if self.embedding_client is None or self._embedding_disabled:
            return None
        vectors = self.embedding_client.embed(texts)
        if vectors is None:
            self._embedding_disabled = True
        return vectors

    def _ensure_embeddings(self, chunks: Sequence[Chunk]) -> bool:
        missing = [
            chunk for chunk in chunks if chunk.chunk_id not in self._embeddings
        ]
        if not missing:
            return True
        vectors = self._embed([chunk.text for chunk in missing])
        if vectors is None:
            return False
        for chunk, vector in zip(missing, vectors):
            self._embeddings[chunk.chunk_id] = vector
        return True

    def retrieve(
        self,
        query: str,
        top_k: int = MAX_TOP_K,
        knowledge_base_ids: Sequence[str] | None = None,
    ) -> list[RetrievedChunk]:
        query = str(query or "").strip()
        if not query:
            return []
        top_k = max(1, min(MAX_TOP_K, int(top_k)))
        with self._lock:
            chunks = self._filtered(knowledge_base_ids)
            if not chunks:
                return []
            index = BM25Index(chunks)
            scored = index.search(query, limit=max(top_k * 8, top_k))
            if not scored:
                return []
            # BM25 can match a single common bigram in an otherwise unrelated
            # question.  Require at least 20% query-token coverage so a
            # no-evidence question truthfully returns noHit instead of a
            # spurious citation.
            query_tokens = set(tokenize(query))
            filtered: list[tuple[int, float]] = []
            for chunk_index, score in scored:
                chunk_tokens = set(tokenize(chunks[chunk_index].text))
                if not query_tokens:
                    continue
                coverage = len(query_tokens & chunk_tokens) / len(query_tokens)
                if coverage >= MIN_QUERY_COVERAGE:
                    filtered.append((chunk_index, score))
            if not filtered:
                return []
            maximum = max(score for _, score in filtered) or 1.0
            results = [
                (
                    chunk_index,
                    score / maximum,
                )
                for chunk_index, score in filtered
            ]

            query_vector: list[float] | None = None
            if (
                self.embedding_client is not None
                and not self._embedding_disabled
                and self._ensure_embeddings(chunks)
            ):
                vectors = self._embed([query])
                if vectors:
                    query_vector = vectors[0]

            final: list[RetrievedChunk] = []
            for chunk_index, bm25_score in results:
                chunk = chunks[chunk_index]
                combined = bm25_score
                if query_vector is not None:
                    document_vector = self._embeddings.get(chunk.chunk_id)
                    if document_vector:
                        cosine = max(
                            0.0, _cosine(query_vector, document_vector)
                        )
                        combined = 0.65 * bm25_score + 0.35 * cosine
                final.append(RetrievedChunk(chunk=chunk, score=round(combined, 6)))
            final.sort(key=lambda item: item.score, reverse=True)
            return final[:top_k]

    def search(
        self,
        query: str,
        top_k: int = MAX_TOP_K,
        knowledge_base_ids: Sequence[str] | None = None,
    ) -> list[RetrievedChunk]:
        return self.retrieve(query, top_k, knowledge_base_ids)


def default_knowledge_base(
    knowledge_dir: str | Path | None = None,
    embedding_client: OpenAIEmbeddingClient | None = None,
    *,
    max_documents: int = MAX_KNOWLEDGE_DOCUMENTS,
    max_total_bytes: int = MAX_KNOWLEDGE_TOTAL_BYTES,
    max_document_bytes: int = MAX_KNOWLEDGE_DOCUMENT_BYTES,
) -> KnowledgeBase:
    """Load the seeded knowledge directory (empty base when absent)."""
    base = KnowledgeBase(embedding_client)
    root = Path(knowledge_dir) if knowledge_dir else DEFAULT_KNOWLEDGE_DIR
    base.add_documents(
        load_directory(
            root,
            max_documents=max_documents,
            max_total_bytes=max_total_bytes,
            max_document_bytes=max_document_bytes,
        )
    )
    return base
