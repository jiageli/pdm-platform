"""Configuration for the PDM AI service.

All values come from environment variables.  Secrets (API keys) are marked
``repr=False`` and are never rendered in logs or API responses.  The P0-A
``/health`` contract is preserved exactly: the three generic ``PDM_LLM_*``
variables still drive ``model_configured`` and a partially filled
configuration never prevents startup.

P1-ready routing adds an optional DeepSeek backup and optional mechanism /
embedding endpoints.  If any of those are absent the service degrades to
rule-based output instead of failing to start.
"""

from __future__ import annotations

import os
from dataclasses import dataclass, field
from pathlib import Path
from typing import Mapping


def _env(env: Mapping[str, str], name: str, default: str = "") -> str:
    value = env.get(name)
    if value is None:
        return default
    return str(value).strip()


def _first(env: Mapping[str, str], *names: str, default: str = "") -> str:
    """Return the first non-empty environment value among ``names``."""
    for name in names:
        value = _env(env, name)
        if value:
            return value
    return default


def _int(env: Mapping[str, str], name: str, default: int, minimum: int = 0) -> int:
    raw = _env(env, name)
    if not raw:
        return default
    try:
        value = int(raw)
    except ValueError:
        return default
    return max(minimum, value)


def _float(env: Mapping[str, str], name: str, default: float, minimum: float = 0.0) -> float:
    raw = _env(env, name)
    if not raw:
        return default
    try:
        value = float(raw)
    except ValueError:
        return default
    return max(minimum, value)


def _bool(env: Mapping[str, str], name: str, default: bool = False) -> bool:
    raw = _env(env, name).lower()
    if not raw:
        return default
    return raw in {"1", "true", "yes", "on", "y"}


@dataclass(frozen=True)
class Settings:
    """Runtime settings.

    The whole LLM/backup/embedding group is excluded from ``repr`` so a stray
    ``repr(settings)`` in a log line cannot disclose an endpoint, credential
    or model.  ``model_configured`` only reflects the generic P0-A
    ``PDM_LLM_*`` triple, keeping ``GET /health`` backward compatible.
    """

    service_name: str = "pdm-ai"
    phase: str = "P0-A"

    # Primary model: Qwen (generic PDM_LLM_* names are accepted as aliases).
    llm_base_url: str = field(default="", repr=False)
    llm_api_key: str = field(default="", repr=False)
    llm_model: str = field(default="", repr=False)

    # Backup model: DeepSeek (optional).
    llm_backup_base_url: str = field(default="", repr=False)
    llm_backup_api_key: str = field(default="", repr=False)
    llm_backup_model: str = field(default="", repr=False)

    llm_timeout_seconds: float = 10.0
    llm_max_retries: int = 2
    # Whole-request budget for synchronous advise/QA generation.  The P1
    # contract caps end-to-end latency at 12 s, so the router must stop even
    # when a provider keeps timing out.
    llm_total_budget_seconds: float = 12.0
    llm_circuit_failures: int = 3
    llm_circuit_cooldown_seconds: float = 60.0
    # The injected P1 reasoning models spend most of a 10 s timeout on hidden
    # chain-of-thought before emitting the small JSON contract.  PDM only
    # needs the structured answer, so thinking is disabled per request via
    # ``chat_template_kwargs`` (supported by the internal vLLM-compatible
    # gateway).  Operators can turn it off for providers that reject the
    # extra field; the client also retries once without it on HTTP 400.
    llm_disable_thinking: bool = True

    # Mechanism model service; empty means the deterministic rule stub.
    # PDM_MECHANISM_MODE selects stub|mock|remote.  ``mock`` only enables the
    # explicit test fixtures (mockScenario); it never claims a trained model.
    mechanism_service_url: str = field(default="", repr=False)
    mechanism_timeout_seconds: float = 10.0
    mechanism_mode: str = "stub"

    # Optional embedding endpoint for hybrid RAG; empty means BM25 only.
    embedding_base_url: str = field(default="", repr=False)
    embedding_api_key: str = field(default="", repr=False)
    embedding_model: str = field(default="", repr=False)
    embedding_timeout_seconds: float = 10.0

    knowledge_dir: str = ""
    # Bounded local-corpus load.  The 256 MB AI container cannot be allowed to
    # read an arbitrary directory into memory; the loader still reads one file
    # at a time and stops at these aggregate limits.
    knowledge_max_documents: int = 2_000
    knowledge_max_total_bytes: int = 16_000_000
    knowledge_max_document_bytes: int = 2_000_000
    web_search_default: bool = False
    log_level: str = "INFO"

    # P0-B exposure policy: the deployed surface is ``GET /health`` only.
    # The AI-02/AI-03 ``/v1`` routes stay in the codebase for P1, but they are
    # not mounted unless an operator explicitly opts in *and* supplies a
    # bearer token.  This keeps the unauthenticated P1-ready surface off the
    # P0-B network without deleting the P1 work.
    enable_v1: bool = False
    api_token: str = field(default="", repr=False)
    max_body_bytes: int = 1_048_576

    @property
    def model_configured(self) -> bool:
        return bool(self.llm_base_url and self.llm_api_key and self.llm_model)

    @property
    def backup_configured(self) -> bool:
        return bool(
            self.llm_backup_base_url
            and self.llm_backup_api_key
            and self.llm_backup_model
        )

    @property
    def embedding_configured(self) -> bool:
        return bool(
            self.embedding_base_url
            and self.embedding_api_key
            and self.embedding_model
        )

    @property
    def mechanism_configured(self) -> bool:
        return bool(self.mechanism_service_url)

    @property
    def normalized_mechanism_mode(self) -> str:
        value = str(self.mechanism_mode or "stub").strip().lower()
        return value if value in {"stub", "mock", "remote"} else "stub"

    @classmethod
    def from_env(cls, env: Mapping[str, str] | None = None) -> "Settings":
        source: Mapping[str, str] = os.environ if env is None else env

        # Generic PDM_LLM_* remain the canonical P0-A names.  Provider-specific
        # names take precedence when present so two providers can be configured
        # side by side.
        primary_base = _first(
            source, "PDM_QWEN_BASE_URL", "QWEN_BASE_URL", "PDM_LLM_BASE_URL"
        )
        primary_key = _first(
            source, "PDM_QWEN_API_KEY", "QWEN_API_KEY", "PDM_LLM_API_KEY"
        )
        primary_model = _first(
            source, "PDM_QWEN_MODEL", "QWEN_MODEL", "PDM_LLM_MODEL"
        )
        backup_base = _first(
            source,
            "PDM_DEEPSEEK_BASE_URL",
            "DEEPSEEK_BASE_URL",
            "PDM_LLM_BACKUP_BASE_URL",
            "PDM_LLM_FALLBACK_BASE_URL",
        )
        backup_key = _first(
            source,
            "PDM_DEEPSEEK_API_KEY",
            "DEEPSEEK_API_KEY",
            "PDM_LLM_BACKUP_API_KEY",
            "PDM_LLM_FALLBACK_API_KEY",
        )
        backup_model = _first(
            source,
            "PDM_DEEPSEEK_MODEL",
            "DEEPSEEK_MODEL",
            "PDM_LLM_BACKUP_MODEL",
            "PDM_LLM_FALLBACK_MODEL",
        )

        default_knowledge = str(
            (Path(__file__).resolve().parent.parent / "knowledge").resolve()
        )

        return cls(
            service_name=_env(source, "PDM_AI_SERVICE_NAME", "pdm-ai")
            or "pdm-ai",
            phase="P0-A",
            llm_base_url=primary_base,
            llm_api_key=primary_key,
            llm_model=primary_model,
            llm_backup_base_url=backup_base,
            llm_backup_api_key=backup_key,
            llm_backup_model=backup_model,
            llm_timeout_seconds=_float(
                source, "PDM_LLM_TIMEOUT_SECONDS", 10.0, minimum=0.1
            ),
            llm_max_retries=_int(source, "PDM_LLM_MAX_RETRIES", 2),
            llm_total_budget_seconds=_float(
                source, "PDM_LLM_TOTAL_BUDGET_SECONDS", 12.0, minimum=0.1
            ),
            llm_circuit_failures=_int(
                source, "PDM_LLM_CIRCUIT_FAILURES", 3, minimum=1
            ),
            llm_circuit_cooldown_seconds=_float(
                source, "PDM_LLM_CIRCUIT_COOLDOWN_SECONDS", 60.0, minimum=0.1
            ),
            llm_disable_thinking=_bool(
                source, "PDM_LLM_DISABLE_THINKING", True
            ),
            mechanism_service_url=_first(
                source, "PDM_MODEL_SERVICE_URL", "MODEL_SERVICE_URL"
            ),
            mechanism_timeout_seconds=_float(
                source, "PDM_MODEL_TIMEOUT_SECONDS", 10.0, minimum=0.1
            ),
            # P1 named this switch PDM_MECHANISM_MODE; the P2 delivery
            # contract uses PDM_MODEL_MODE=stub|remote.  Accept both, with the
            # older explicit name taking precedence so an existing deployment
            # cannot change behaviour by inheriting a platform-wide variable.
            mechanism_mode=(
                _first(
                    source,
                    "PDM_MECHANISM_MODE",
                    "PDM_MODEL_MODE",
                    default="stub",
                ).lower()
                or "stub"
            ),
            embedding_base_url=_first(
                source,
                "PDM_EMBEDDING_BASE_URL",
                "PDM_EMBED_BASE_URL",
            ),
            embedding_api_key=_first(
                source,
                "PDM_EMBEDDING_API_KEY",
                "PDM_EMBED_API_KEY",
            ),
            embedding_model=_first(
                source,
                "PDM_EMBEDDING_MODEL",
                "PDM_EMBED_MODEL",
            ),
            embedding_timeout_seconds=_float(
                source, "PDM_EMBEDDING_TIMEOUT_SECONDS", 10.0, minimum=0.1
            ),
            knowledge_dir=_env(source, "PDM_KNOWLEDGE_DIR", default_knowledge)
            or default_knowledge,
            knowledge_max_documents=_int(
                source, "PDM_KNOWLEDGE_MAX_DOCUMENTS", 2_000, minimum=0
            ),
            knowledge_max_total_bytes=_int(
                source, "PDM_KNOWLEDGE_MAX_TOTAL_BYTES", 16_000_000, minimum=0
            ),
            knowledge_max_document_bytes=_int(
                source, "PDM_KNOWLEDGE_MAX_DOCUMENT_BYTES", 2_000_000, minimum=0
            ),
            web_search_default=_bool(source, "PDM_WEB_SEARCH_DEFAULT", False),
            log_level=_env(source, "PDM_LOG_LEVEL", "INFO").upper() or "INFO",
            enable_v1=_bool(source, "PDM_AI_ENABLE_V1", False),
            api_token=_first(source, "PDM_AI_API_TOKEN", "AI_API_TOKEN"),
            max_body_bytes=_int(
                source, "PDM_AI_MAX_BODY_BYTES", 1_048_576, minimum=1024
            ),
        )

    def public_dict(self) -> dict[str, object]:
        """Safe projection; deliberately excludes endpoints, keys and models."""
        return {
            "service": self.service_name,
            "phase": self.phase,
            "model_configured": self.model_configured,
        }

    def capabilities(self) -> dict[str, object]:
        """Non-secret capability summary for ``/v1/contracts``.

        Base URLs, API keys and model identifiers are intentionally omitted.
        """
        _remote_active = (
            self.normalized_mechanism_mode == "remote"
            and self.mechanism_configured
        )
        return {
            "llm": {
                "primary": "primary",
                "backup": "fallback" if self.backup_configured else None,
                "configured": self.model_configured,
                "timeoutSeconds": self.llm_timeout_seconds,
                "maxRetries": self.llm_max_retries,
                "totalBudgetSeconds": self.llm_total_budget_seconds,
                "circuitFailures": self.llm_circuit_failures,
                "circuitCooldownSeconds": self.llm_circuit_cooldown_seconds,
                "thinkingDisabled": self.llm_disable_thinking,
            },
            "mechanism": {
                "mode": "MODEL" if _remote_active else "STUB",
                "requestMode": self.normalized_mechanism_mode,
                # A configured remote endpoint is a real integration; only
                # stub/mock (or a failed remote call, reported per response)
                # is labelled mock.  The old code labelled every remote
                # configuration mock=true, which hid real calls.
                "mock": not _remote_active,
                "configured": self.mechanism_configured,
                # Remote model versions are only known from the response, so
                # do not publish a placeholder as if it were the remote
                # version.  The rule stub that remains available as the
                # fallback is identified separately.
                "modelVersion": None if _remote_active else "rules-stub-v1",
                "mockVersion": None if _remote_active else "rules-stub-v1",
                "fallbackVersion": "rules-stub-v1",
            },
            "statuses": [
                "OK",
                "DEGRADED",
                "FAILED",
                "BLOCKED",
                "NO_HIT",
                "NO_MECHANISM",
            ],
            "citationWhitelist": True,
            "rag": {
                "retriever": "bm25",
                "embedding": self.embedding_configured,
                "topK": 5,
                "webSearchDefault": self.web_search_default,
                "maxDocuments": self.knowledge_max_documents,
                "maxTotalBytes": self.knowledge_max_total_bytes,
                "maxDocumentBytes": self.knowledge_max_document_bytes,
            },
            "safety": {
                "blockForbiddenOperations": True,
                "blockAbsoluteClaims": True,
                "retryThenDegrade": True,
            },
            "confidence": {
                "confirmed": 0.75,
                "observed": 0.60,
            },
        }
