"""Pydantic request/response contracts for AI-02 (diagnosis) and AI-03 (QA).

Field names are the public JSON names (camelCase).  Every response carries a
``contract`` marker so callers cannot confuse the two contracts, and request
IDs are echoed for traceability.  The models are intentionally additive: P0-B
does not call these endpoints yet, so the P0-A ``/health`` contract is
untouched.
"""

from __future__ import annotations

import math
from datetime import datetime, timezone
from typing import Any, Literal

from pydantic import (
    AliasChoices,
    BaseModel,
    ConfigDict,
    Field,
    field_validator,
    model_validator,
)

from .mechanism import confidence_label, confidence_text

CONTRACT_AI02 = "AI-02"
CONTRACT_AI03 = "AI-03"


def _utc_now_iso() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds").replace(
        "+00:00", "Z"
    )


class APIModel(BaseModel):
    """Base model with permissive input and stable camelCase output."""

    model_config = ConfigDict(
        extra="ignore",
        populate_by_name=True,
        str_strip_whitespace=True,
    )


class APIError(Exception):
    """Structured business error rendered by ``app.main``.

    ``message`` never includes user input, prompts, endpoints or credentials.
    """

    def __init__(self, status_code: int, code: str, message: str) -> None:
        super().__init__(code)
        self.status_code = int(status_code)
        self.code = str(code)
        self.message = str(message)


class Citation(APIModel):
    """A retrieved knowledge chunk.

    ``sourceId`` is always the stable document ID (never a position-only
    index) so the UI can show a traceable citation.
    """

    sourceId: str
    title: str = ""
    snippet: str = ""
    score: float = 0.0
    knowledgeBaseId: str | None = None
    chunkId: str = ""
    source: str = "KB"
    # Filled by the backend when it maps chunks to persisted documents; the
    # AI service only knows retrieval IDs and never invents URLs.
    documentId: str | None = None
    documentUrl: str | None = None


class TelemetryInput(APIModel):
    pointId: str | None = None
    pointCode: str | None = None
    paramCode: str | None = None
    name: str | None = None
    value: float | None = None
    unit: str = ""
    quality: str = "GOOD"
    ts: str | None = None
    threshold: float | None = None
    thresholdValue: float | None = None
    direction: str | None = None
    rangeMin: float | None = None
    rangeMax: float | None = None
    sensorAnomaly: bool = False

    _finite_value = field_validator("value", "threshold", "thresholdValue")(
        lambda cls, value: _finite_or_raise(value)
    )


class AlarmInput(APIModel):
    alarmId: str | None = Field(
        default=None,
        validation_alias=AliasChoices("alarmId", "id"),
    )
    level: str = Field(
        default="ALARM",
        validation_alias=AliasChoices("level", "alarmLevel"),
    )
    type: str = Field(
        default="THRESHOLD",
        validation_alias=AliasChoices("type", "alarmType"),
    )
    paramCode: str | None = None
    pointId: str | None = None
    value: float | None = None
    thresholdValue: float | None = None
    message: str = ""
    status: str = "OPEN"
    ts: str | None = None


class KnowledgeDocumentInput(APIModel):
    """One retrieval snippet passed from the backend (never the full store).

    The backend sends at most five Top-5 chunks of <=400 characters so the AI
    container stays inside its 256 MB limit and the prompt cannot grow without
    bound.
    """

    sourceId: str = Field(
        min_length=1,
        max_length=120,
        validation_alias=AliasChoices("sourceId", "id", "docId"),
    )
    title: str = Field(default="", max_length=300)
    text: str = Field(
        min_length=1,
        max_length=400,
        validation_alias=AliasChoices("text", "content", "body"),
    )
    knowledgeBaseId: str = Field(
        default="inline",
        max_length=120,
        validation_alias=AliasChoices(
            "knowledgeBaseId", "kbId", "knowledge_base_id"
        ),
    )
    metadata: dict[str, Any] = Field(default_factory=dict)

    @field_validator("text")
    @classmethod
    def _non_empty(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("text must not be empty")
        return value


class FaultCandidate(APIModel):
    faultCode: str
    name: str = ""
    probability: float = Field(
        default=0.0,
        validation_alias=AliasChoices("probability", "confidence", "prob"),
    )
    evidence: list[str] = Field(default_factory=list)
    severity: str = "MEDIUM"
    confidenceLabel: str = ""

    @field_validator("probability")
    @classmethod
    def _clamp_probability(cls, value: float) -> float:
        return max(0.0, min(1.0, float(value)))

    @model_validator(mode="after")
    def _fill_label(self) -> "FaultCandidate":
        if not self.confidenceLabel:
            self.confidenceLabel = confidence_label(self.probability)
        if not self.name:
            self.name = self.faultCode
        return self


class MechanismResult(APIModel):
    """Mechanism adapter output embedded in AI-02.

    ``mode`` is ``MODEL``, ``STUB`` or ``STUB_FALLBACK``; ``modelVersion``
    always states which mechanism produced the conclusion so callers never
    mistake a stub for a trained model.
    """

    contract: Literal["AI-02"] = CONTRACT_AI02
    mode: str = "STUB"
    # STUB/STUB_FALLBACK must set this true so callers can never report a
    # fixture or rule stub as a trained-model result (C-14).
    mock: bool = False
    modelVersion: str = "rules-stub-v1"
    condition: str = Field(
        default="UNKNOWN",
        validation_alias=AliasChoices("condition", "operatingCondition"),
    )
    diagnosisEligible: bool = False
    faults: list[FaultCandidate] = Field(
        default_factory=list,
        validation_alias=AliasChoices("faults", "topFaults", "candidates"),
    )
    notes: list[str] = Field(default_factory=list)
    source: str = "RULE_STUB"
    fallbackReason: str | None = None


class DiagnosisRequest(APIModel):
    requestId: str | None = None
    equipmentId: str | None = Field(
        default=None,
        validation_alias=AliasChoices("equipmentId", "deviceId"),
    )
    equipmentName: str = Field(
        default="设备",
        validation_alias=AliasChoices("equipmentName", "deviceName"),
    )
    equipmentType: str | None = None
    condition: str | None = Field(
        default=None,
        validation_alias=AliasChoices("condition", "operatingCondition"),
    )
    speedHz: float | None = Field(
        default=None,
        validation_alias=AliasChoices("speedHz", "speed"),
    )
    telemetry: list[TelemetryInput] = Field(
        default_factory=list,
        validation_alias=AliasChoices(
            "telemetry", "sensorData", "signals", "points"
        ),
    )
    alarms: list[AlarmInput] = Field(default_factory=list)
    mechanism: MechanismResult | None = None
    faults: list[FaultCandidate] = Field(default_factory=list)
    # Contract-test fixture; only honored when PDM_MECHANISM_MODE=mock.
    mockScenario: Literal[
        "GEAR_TOOTH_082", "GEAR_TOOTH_065", "GEAR_TOOTH_055"
    ] | None = None
    knowledgeBaseIds: list[str] = Field(
        default_factory=list,
        max_length=10,
        validation_alias=AliasChoices(
            "knowledgeBaseIds", "kbIds", "knowledge_base_ids"
        ),
    )
    documents: list[KnowledgeDocumentInput] = Field(
        default_factory=list, max_length=5
    )
    webEnabled: bool | None = Field(
        default=None,
        validation_alias=AliasChoices("webEnabled", "webSearch"),
    )
    topK: int = 5

    @model_validator(mode="before")
    @classmethod
    def _wrap_singletons(cls, data: Any) -> Any:
        if isinstance(data, dict):
            for key in (
                "telemetry",
                "sensorData",
                "signals",
                "points",
                "alarms",
                "faults",
            ):
                if isinstance(data.get(key), dict):
                    data[key] = [data[key]]
        return data

    @field_validator("knowledgeBaseIds", mode="before")
    @classmethod
    def _wrap_kb_ids(cls, value: Any) -> Any:
        if isinstance(value, str):
            return [value] if value.strip() else []
        return value

    @field_validator("topK")
    @classmethod
    def _top_k_range(cls, value: int) -> int:
        return max(1, min(5, int(value)))


class SuggestionAction(APIModel):
    index: int
    action: str
    object: str
    frequency: str
    deadline: str
    text: str


class DiagnosisResponse(APIModel):
    contract: Literal["AI-02"] = CONTRACT_AI02
    requestId: str
    # OK | DEGRADED | FAILED | BLOCKED | NO_MECHANISM
    status: str = "OK"
    analysis: str = ""
    suggestions: list[str] = Field(default_factory=list)
    suggestionText: str = ""
    actions: list[SuggestionAction] = Field(default_factory=list)
    confidence: float = 0.0
    confidenceLabel: str = "RECORDED"
    confidenceText: str = "仅记录"
    safetyNotice: str = ""
    citations: list[Citation] = Field(default_factory=list)
    citationMode: str = "GENERAL"  # KB | GENERAL
    source: str = "RULES"  # MODEL | RULES | RAG | GENERAL
    degraded: bool = False
    degradedReason: str | None = None
    degradedReasonCode: str | None = None
    retryable: bool = False
    llmCalled: bool = False
    safetyRetries: int = 0
    modelVersion: str = "rules-stub-v1"
    mechanism: MechanismResult
    webEnabled: bool = False
    webStatus: str = "DISABLED"
    generatedAt: str = Field(default_factory=_utc_now_iso)


class QARequest(APIModel):
    requestId: str | None = None
    question: str = Field(
        min_length=1,
        max_length=2000,
        validation_alias=AliasChoices("question", "query", "q"),
    )
    knowledgeBaseIds: list[str] = Field(
        default_factory=list,
        max_length=10,
        validation_alias=AliasChoices(
            "knowledgeBaseIds", "kbIds", "knowledge_base_ids"
        ),
    )
    webEnabled: bool | None = Field(
        default=None,
        validation_alias=AliasChoices("webEnabled", "webSearch"),
    )
    topK: int = 5
    documents: list[KnowledgeDocumentInput] = Field(
        default_factory=list, max_length=5
    )

    @model_validator(mode="before")
    @classmethod
    def _wrap_singletons(cls, data: Any) -> Any:
        if isinstance(data, dict) and isinstance(data.get("documents"), dict):
            data["documents"] = [data["documents"]]
        return data

    @field_validator("knowledgeBaseIds", mode="before")
    @classmethod
    def _wrap_kb_ids(cls, value: Any) -> Any:
        if isinstance(value, str):
            return [value] if value.strip() else []
        return value

    @field_validator("question")
    @classmethod
    def _question_non_empty(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("question must not be empty")
        return value

    @field_validator("topK")
    @classmethod
    def _top_k_range(cls, value: int) -> int:
        return max(1, min(5, int(value)))


class QAResponse(APIModel):
    contract: Literal["AI-03"] = CONTRACT_AI03
    requestId: str
    # OK | DEGRADED | FAILED | NO_HIT | BLOCKED
    status: str = "OK"
    answer: str = ""
    citations: list[Citation] = Field(default_factory=list)
    citationMode: str = "GENERAL"  # KB | GENERAL
    noHit: bool = False
    blocked: bool = False
    source: str = "RAG"  # MODEL | RAG | GENERAL | RULES
    safetyNotice: str = ""
    degraded: bool = False
    degradedReason: str | None = None
    degradedReasonCode: str | None = None
    retryable: bool = False
    llmCalled: bool = False
    safetyRetries: int = 0
    modelVersion: str = "rules-v1"
    webEnabled: bool = False
    webStatus: str = "DISABLED"  # DISABLED
    generatedAt: str = Field(default_factory=_utc_now_iso)


class SearchRequest(APIModel):
    query: str = Field(
        min_length=1,
        max_length=2000,
        validation_alias=AliasChoices("query", "question", "q"),
    )
    knowledgeBaseIds: list[str] = Field(
        default_factory=list,
        max_length=10,
        validation_alias=AliasChoices(
            "knowledgeBaseIds", "kbIds", "knowledge_base_ids"
        ),
    )
    webEnabled: bool = Field(
        default=False,
        validation_alias=AliasChoices("webEnabled", "webSearch"),
    )
    topK: int = 5

    @field_validator("knowledgeBaseIds", mode="before")
    @classmethod
    def _wrap_kb_ids(cls, value: Any) -> Any:
        if isinstance(value, str):
            return [value] if value.strip() else []
        return value

    @field_validator("query")
    @classmethod
    def _query_non_empty(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("query must not be empty")
        return value

    @field_validator("topK")
    @classmethod
    def _top_k_range(cls, value: int) -> int:
        return max(1, min(5, int(value)))


class SearchResponse(APIModel):
    query: str
    items: list[Citation] = Field(default_factory=list)
    total: int = 0


class KnowledgeBaseInfo(APIModel):
    id: str
    title: str = ""
    documentCount: int = 0
    chunkCount: int = 0


class KnowledgeBasesResponse(APIModel):
    items: list[KnowledgeBaseInfo] = Field(default_factory=list)


def _finite_or_raise(value: float | None) -> float | None:
    if value is None:
        return None
    if not math.isfinite(float(value)):
        raise ValueError("value must be finite")
    return float(value)


def confidence_fields(probability: float) -> dict[str, str]:
    """Convenience for service code that does not build a FaultCandidate."""
    return {
        "confidenceLabel": confidence_label(probability),
        "confidenceText": confidence_text(probability),
    }
