"""FastAPI routes and orchestration for AI-02 (diagnosis) and AI-03 (QA).

These routes are P1 work: P0-B does not mount them and the backend never calls
the AI service.  ``main.create_app`` mounts this router only when
``PDM_AI_ENABLE_V1=true`` and a bearer token is configured.  ``GET /health``
remains the untouched P0-A contract in ``main.py``.  The orchestration follows
the P1 constraints: no mechanism conclusion means no LLM call; a failed model
call returns deterministic rule advice labelled ``AI 生成失败``; generated text
is safety-checked twice and then degrades.
"""

from __future__ import annotations

import json
import logging
import re
import uuid
from typing import Any, Iterable, Mapping, Sequence

from fastapi import APIRouter, Header, Request, Response

from .config import Settings
from .llm import LLMRouter
from .mechanism import (
    CONFIDENCE_OBSERVED,
    MechanismAdapter,
    MockScenarioForbidden,
    canonical_condition,
    confidence_label,
    confidence_text,
    match_condition,
)
from .rag import (
    DEFAULT_KNOWLEDGE_DIR,
    KnowledgeBase,
    OpenAIEmbeddingClient,
    default_knowledge_base,
)
from .safety import SafetyGuard
from .schemas import (
    APIError,
    Citation,
    DiagnosisRequest,
    DiagnosisResponse,
    FaultCandidate,
    KnowledgeBaseInfo,
    KnowledgeBasesResponse,
    MechanismResult,
    QARequest,
    QAResponse,
    SearchRequest,
    SearchResponse,
    SuggestionAction,
)

ANALYSIS_LIMIT = 300
SUGGESTION_LIMIT = 300
SNIPPET_LIMIT = 180
QA_ANSWER_LIMIT = 500

# Degradation reason codes exposed to the backend for audit metadata.
CODE_LLM_TIMEOUT = "LLM_TIMEOUT"
CODE_LLM_UNAVAILABLE = "LLM_UNAVAILABLE"
CODE_OUTPUT_INCOMPLETE = "OUTPUT_INCOMPLETE"
CODE_CITATION_OUT_OF_SCOPE = "CITATION_OUT_OF_SCOPE"
CODE_SAFETY_DEGRADED = "SAFETY_DEGRADED"
CODE_SAFETY_BLOCKED = "SAFETY_BLOCKED"
CODE_MODEL_NOT_CONFIGURED = "LLM_UNAVAILABLE"

# Source identifiers that look like knowledge citations.  Only matched IDs are
# allowed to remain in a generated answer; anything else triggers a RAG
# fallback instead of leaking a hallucinated citation (C-08 / AI-14).
# ASCII word boundaries (``\b``) fail when a model writes a citation
# directly after Chinese text (e.g. "依据KB-P1-001"), because both sides are
# \w characters.  Use explicit ASCII-only lookarounds so Chinese adjacency is
# still detected while IDs embedded in an alphanumeric run are not.
_CITATION_ID_RE = re.compile(
    r"(?<![A-Za-z0-9_-])KB-[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*(?![A-Za-z0-9_-])",
    re.IGNORECASE,
)

_FAULT_ACTIONS: dict[str, list[tuple[str, str, str, str]]] = {
    "BEARING_WEAR": [
        (
            "复测并记录轴承振动与温度",
            "{eq} 轴承（驱动端/非驱动端）",
            "每 8 小时 1 次",
            "48 小时内完成趋势复核",
        ),
        (
            "检查润滑脂/润滑油状态并补充或更换",
            "{eq} 轴承润滑点",
            "每 7 日 1 次",
            "3 个工作日内完成首次检查",
        ),
    ],
    "MISALIGNMENT": [
        (
            "复测联轴器对中与地脚螺栓紧固状态",
            "{eq} 联轴器及地脚",
            "每 24 小时 1 次",
            "72 小时内完成激光对中复测",
        ),
    ],
    "IMBALANCE": [
        (
            "复测转子振动相位并检查叶轮结垢/缺损",
            "{eq} 转子与叶轮",
            "每 24 小时 1 次",
            "7 日内安排动平衡复核",
        ),
    ],
    "LUBRICATION_FAILURE": [
        (
            "检查油位、油质并按周期换油",
            "{eq} 润滑系统",
            "每 8 小时 1 次",
            "24 小时内完成首次取样",
        ),
    ],
    "COOLING_BLOCKAGE": [
        (
            "清理冷却器/滤网并复测温升",
            "{eq} 冷却系统",
            "每 8 小时 1 次",
            "48 小时内完成清理",
        ),
    ],
    "SEAL_LEAK": [
        (
            "检查机械密封/法兰泄漏并记录泄漏量",
            "{eq} 密封与法兰",
            "每 4 小时 1 次",
            "当班内完成隔离处置",
        ),
    ],
    "FILTER_BLOCKAGE": [
        (
            "检查过滤器压差并清理或更换滤芯",
            "{eq} 过滤器/入口管路",
            "每 8 小时 1 次",
            "48 小时内完成清理",
        ),
    ],
    "DISCHARGE_BLOCKAGE": [
        (
            "检查出口阀位与管路堵塞",
            "{eq} 出口管路",
            "每 8 小时 1 次",
            "24 小时内完成阀门与管路检查",
        ),
    ],
    "MOTOR_OVERLOAD": [
        (
            "复测电流、电压与负载并核对运行工况",
            "{eq} 电机及供电回路",
            "每 2 小时 1 次",
            "当班内完成负载复核",
        ),
    ],
    "WINDING_FAULT": [
        (
            "安排绝缘电阻与直流电阻测试",
            "{eq} 电机绕组",
            "每 24 小时 1 次",
            "72 小时内完成电气预防性试验",
        ),
    ],
    "SENSOR_FAULT": [
        (
            "检查传感器接线、安装与量程并校验",
            "{eq} 相关传感器/测点",
            "每 8 小时 1 次",
            "24 小时内完成校验",
        ),
    ],
    "SPEED_DEVIATION": [
        (
            "核对转速与工况匹配并记录",
            "{eq} 驱动端转速测点",
            "每 8 小时 1 次",
            "48 小时内完成工况复核",
        ),
    ],
    "PROCESS_ANOMALY": [
        (
            "复核工艺参数与测点数据完整性",
            "{eq} 相关测点",
            "每 8 小时 1 次",
            "48 小时内完成复核",
        ),
    ],
}

_GENERAL_ACTIONS = [
    (
        "执行外观、温度、振动与泄漏巡检",
        "{eq} 整机",
        "每 8 小时 1 次",
        "当班内完成",
    ),
    (
        "复核工况与测点数据完整性",
        "{eq} 测点与工况参数",
        "每 30 日 1 次",
        "7 日内补齐缺失工况",
    ),
]

_LOW_CONFIDENCE_ACTIONS = [
    (
        "持续关注并复测关键参数趋势",
        "{eq} 相关测点",
        "每 24 小时 1 次",
        "7 日内完成趋势复核",
    ),
    (
        "复核机理证据与工况参数",
        "{eq} 工况与告警记录",
        "每 7 日 1 次",
        "下次诊断前完成",
    ),
]


def _clip(text: Any, limit: int) -> str:
    value = str(text or "").strip()
    if len(value) <= limit:
        return value
    if limit <= 1:
        return value[:limit]
    return value[: limit - 1].rstrip("，,；;。 ") + "…"


def _snippet(text: Any, limit: int = SNIPPET_LIMIT) -> str:
    """Flatten a knowledge chunk into a readable citation snippet."""
    value = str(text or "").strip()
    value = re.sub(r"^#+\s*[^\n]*\n+", "", value)
    value = re.sub(r"\s+", " ", value).strip()
    return _clip(value, limit)


def _fit_suggestions(lines: Sequence[str], limit: int = SUGGESTION_LIMIT) -> str:
    """Join numbered suggestions without exceeding the 300-character cap."""
    kept: list[str] = []
    used = 0
    for index, line in enumerate(lines, start=1):
        numbered = f"{index}. {_clip(line, max(8, limit))}"
        if not kept:
            numbered = _clip(numbered, limit)
            kept.append(numbered)
            used = len(numbered)
            continue
        before = used + 1
        remaining = limit - before
        if remaining < 8:
            break
        if len(numbered) > remaining:
            numbered = _clip(numbered, remaining)
        if numbered:
            kept.append(numbered)
            used = before + len(numbered)
    return "\n".join(kept)


def _request_id(header_value: str | None, body_value: str | None) -> str:
    value = (header_value or body_value or "").strip()
    if value:
        return value[:128]
    return uuid.uuid4().hex


def _dedupe_faults(faults: Iterable[Mapping[str, Any]]) -> list[dict[str, Any]]:
    merged: dict[str, dict[str, Any]] = {}
    for fault in faults:
        code = str(fault.get("faultCode") or "")
        if not code:
            continue
        probability = float(fault.get("probability") or 0.0)
        existing = merged.get(code)
        if existing is None or probability > existing["probability"]:
            item = dict(fault)
            item["probability"] = probability
            item["confidenceLabel"] = confidence_label(probability)
            merged[code] = item
    result = sorted(
        merged.values(), key=lambda item: item["probability"], reverse=True
    )
    return result[:3]


def _citation_whitelist(citations: Sequence[Citation]) -> set[str]:
    allowed: set[str] = set()
    for citation in citations:
        if citation.sourceId:
            allowed.add(citation.sourceId)
        if citation.chunkId:
            allowed.add(citation.chunkId)
    return allowed


def _invalid_citation_ids(
    text: str, citations: Sequence[Citation]
) -> list[str]:
    """Return source IDs that are not in this request's Top-5 whitelist.

    Only KB-style IDs are scanned so ordinary numbers/prose are ignored.  If a
    model invents ``KB-P1-001`` the caller degrades to a retrieval excerpt and
    the fabricated ID never appears in the response.
    """
    allowed = {item.casefold() for item in _citation_whitelist(citations)}
    return sorted(
        {
            match.group(0)
            for match in _CITATION_ID_RE.finditer(str(text or ""))
            if match.group(0).casefold() not in allowed
        }
    )


def _first_valid_citation(
    citations: Sequence[Citation],
) -> Citation | None:
    return citations[0] if citations else None


def _failure_code(error_code: str) -> str:
    code = str(error_code or "").upper()
    if code == "TIMEOUT":
        return CODE_LLM_TIMEOUT
    if code in {"INVALID_JSON", "EMPTY_RESPONSE", "INVALID_RESPONSE"}:
        return CODE_OUTPUT_INCOMPLETE
    if code == "NOT_CONFIGURED":
        return CODE_MODEL_NOT_CONFIGURED
    return CODE_LLM_UNAVAILABLE


def _failure_reason(code: str, suffix: str) -> str:
    labels = {
        CODE_LLM_TIMEOUT: "LLM 调用超时",
        CODE_LLM_UNAVAILABLE: "模型不可用",
        CODE_OUTPUT_INCOMPLETE: "模型输出不完整",
        CODE_MODEL_NOT_CONFIGURED: "模型未配置",
        CODE_CITATION_OUT_OF_SCOPE: "引用不在检索白名单",
        CODE_SAFETY_DEGRADED: "安全规则二次命中",
    }
    return f"AI 生成失败：{labels.get(code, code)}，{suffix}"


def _parse_suggestion(
    item: Any,
) -> tuple[str, str, str, str, str] | None:
    """Normalize one model suggestion; return None when required fields miss.

    The model is asked for action/object/frequency/deadline, but a compact
    ``text`` string (``动作，对象：…；频次：…；时限：…。``) is also accepted.
    Missing critical fields degrade the whole answer as OUTPUT_INCOMPLETE
    instead of silently inventing generic values.
    """
    if isinstance(item, Mapping):
        action = str(item.get("action") or "").strip()
        object_text = str(item.get("object") or "").strip()
        frequency = str(item.get("frequency") or "").strip()
        deadline = str(item.get("deadline") or "").strip()
        text = str(item.get("text") or "").strip()
    else:
        action = object_text = frequency = deadline = ""
        text = str(item or "").strip()
    if not text:
        if not (action and object_text and frequency and deadline):
            return None
        text = (
            f"{action}，对象：{object_text}；频次：{frequency}；"
            f"时限：{deadline}。"
        )
    object_match = re.search(r"对象[：:]\s*([^；;。\n]+)", text)
    frequency_match = re.search(r"频次[：:]\s*([^；;。\n]+)", text)
    deadline_match = re.search(r"时限[：:]\s*([^；;。\n]+)", text)
    if object_match and not object_text:
        object_text = object_match.group(1).strip()
    if frequency_match and not frequency:
        frequency = frequency_match.group(1).strip()
    if deadline_match and not deadline:
        deadline = deadline_match.group(1).strip()
    if not action:
        action = re.split(r"[，,；;。]|对象[：:]", text, maxsplit=1)[0].strip()
    if not action:
        action = "按建议执行"
    if not object_text:
        return None
    if not frequency and not deadline:
        return None
    # Requirement: every action carries action + object + frequency/deadline.
    if not frequency:
        frequency = "按规程周期"
    if not deadline:
        deadline = "按计划"
    body = (
        f"{action}，对象：{object_text}；频次：{frequency}；"
        f"时限：{deadline}。"
    )
    # Always rebuild text with stable markers; this preserves safety scanning
    # without trusting model formatting.
    return action, object_text, frequency, deadline, body


class AIService:
    """Application service; all external calls are injectable for tests."""

    def __init__(
        self,
        settings: Settings | None = None,
        knowledge_base: KnowledgeBase | None = None,
        llm_router: LLMRouter | None = None,
        mechanism_adapter: MechanismAdapter | None = None,
    ) -> None:
        self.settings = settings or Settings.from_env()
        self._logger = logging.getLogger("pdm.ai")
        self.guard = SafetyGuard(
            secrets=[
                self.settings.llm_api_key,
                self.settings.llm_backup_api_key,
                self.settings.embedding_api_key,
                # Defence in depth: the /v1 bearer token never appears in a
                # response or log field today, but redact it if an exception
                # string or a future log field ever carries it.
                self.settings.api_token,
            ]
        )
        embedding = None
        if self.settings.embedding_configured:
            embedding = OpenAIEmbeddingClient(
                self.settings.embedding_base_url,
                self.settings.embedding_api_key,
                self.settings.embedding_model,
                self.settings.embedding_timeout_seconds,
            )
        if knowledge_base is not None:
            self.kb = knowledge_base
        else:
            directory = self.settings.knowledge_dir or str(DEFAULT_KNOWLEDGE_DIR)
            self.kb = default_knowledge_base(
                directory,
                embedding,
                max_documents=self.settings.knowledge_max_documents,
                max_total_bytes=self.settings.knowledge_max_total_bytes,
                max_document_bytes=self.settings.knowledge_max_document_bytes,
            )
        self.mechanism = mechanism_adapter or MechanismAdapter(
            self.settings.mechanism_service_url,
            self.settings.mechanism_timeout_seconds,
            self.settings.normalized_mechanism_mode,
        )
        self.llm = llm_router or LLMRouter(self.settings)

    # ------------------------------------------------------------------
    # Shared helpers
    # ------------------------------------------------------------------
    def _citations(self, retrieved: Sequence[Any]) -> list[Citation]:
        items: list[Citation] = []
        for item in retrieved:
            metadata = getattr(item.chunk, "metadata", None) or {}
            items.append(
                Citation(
                    sourceId=item.chunk.source_id,
                    title=item.chunk.title,
                    snippet=_snippet(item.chunk.text, SNIPPET_LIMIT),
                    score=float(item.score),
                    knowledgeBaseId=item.chunk.knowledge_base_id,
                    chunkId=item.chunk.chunk_id,
                    source="KB",
                    documentId=str(metadata.get("documentId") or "") or None,
                    documentUrl=str(metadata.get("documentUrl") or "") or None,
                )
            )
        return items

    def _retrieval_query(
        self, request: DiagnosisRequest, mechanism: Mapping[str, Any]
    ) -> str:
        parts: list[str] = [
            request.equipmentName or "",
            request.equipmentType or "",
            str(mechanism.get("condition") or ""),
        ]
        for fault in mechanism.get("faults") or []:
            parts.append(str(fault.get("name") or ""))
            parts.append(str(fault.get("faultCode") or ""))
        for item in request.telemetry[:5]:
            parts.append(str(item.paramCode or item.name or ""))
        return " ".join(part for part in parts if part)

    def _mechanism_result(
        self, request: DiagnosisRequest, request_id: str
    ) -> dict[str, Any]:
        if request.mechanism is not None:
            normalized = MechanismAdapter.normalize(
                request.mechanism.model_dump(by_alias=False)
            )
            if normalized.get("condition") == "UNKNOWN":
                local_condition = canonical_condition(request.condition)
                if local_condition == "UNKNOWN":
                    local_condition = match_condition(request.speedHz)
                normalized["condition"] = local_condition
            if request.faults:
                normalized["faults"] = _dedupe_faults(
                    list(normalized.get("faults") or [])
                    + [fault.model_dump() for fault in request.faults]
                )
            top = (
                float(normalized["faults"][0]["probability"])
                if normalized.get("faults")
                else 0.0
            )
            normalized["diagnosisEligible"] = bool(
                normalized["condition"] != "UNKNOWN"
                and top >= CONFIDENCE_OBSERVED
            )
            return normalized
        payload = request.model_dump(by_alias=False)
        payload["requestId"] = request_id
        return self.mechanism.analyze(payload)

    def _safety_notice(
        self, mechanism: Mapping[str, Any], extra: str = ""
    ) -> str:
        parts: list[str] = [extra] if extra else []
        for fault in mechanism.get("faults") or []:
            parts.append(str(fault.get("name") or ""))
            parts.extend(str(x) for x in (fault.get("evidence") or []))
        return self.guard.safety_notice(" ".join(parts))

    def _actions_for(
        self, mechanism: Mapping[str, Any], equipment_name: str
    ) -> list[tuple[str, str, str, str]]:
        faults = list(mechanism.get("faults") or [])
        top = faults[0] if faults else None
        if not top:
            return _GENERAL_ACTIONS
        if float(top.get("probability") or 0.0) < CONFIDENCE_OBSERVED:
            return _LOW_CONFIDENCE_ACTIONS
        code = str(top.get("faultCode") or "PROCESS_ANOMALY")
        return _FAULT_ACTIONS.get(code, _FAULT_ACTIONS["PROCESS_ANOMALY"])

    def _rule_output(
        self,
        request: DiagnosisRequest,
        mechanism: Mapping[str, Any],
        citations: Sequence[Citation],
        *,
        status: str,
        reason: str | None,
        reason_code: str | None,
        retryable: bool,
        llm_called: bool,
        model_version: str,
        safety_retries: int = 0,
    ) -> DiagnosisResponse:
        equipment = request.equipmentName or request.equipmentId or "设备"
        faults = list(mechanism.get("faults") or [])
        top = faults[0] if faults else None
        probability = float(top.get("probability") or 0.0) if top else 0.0
        condition = str(mechanism.get("condition") or "UNKNOWN")
        mode = str(mechanism.get("mode") or "STUB")

        if top and condition != "UNKNOWN":
            analysis = (
                f"工况 {condition}；{top.get('name') or top.get('faultCode')} "
                f"置信度 {probability:.2f}（{confidence_text(probability)}），"
            )
            evidence = top.get("evidence") or []
            if evidence:
                analysis += "证据：" + str(evidence[0]) + "。"
            # Product-facing prose stays free of stub/mock jargon (U-02).
            # Truthful mechanism mode/version/mock remain in the structured
            # ``mechanism`` object for the 系统管理 page and audit.
            if mode in {"STUB", "STUB_FALLBACK"}:
                analysis += "结论由本地规则推理生成，已按阈值与置信度分级，请结合现场复核。"
            else:
                analysis += "结论由机理模型生成，请结合现场复核。"
        elif condition == "UNKNOWN":
            analysis = (
                "工况未知或不在 20/30/40Hz ±5% 范围内，仅展示数据，"
                "不进行故障推理；请补录工况后重新诊断。"
            )
        else:
            analysis = (
                f"工况 {condition}；未发现有效越限或告警证据，"
                "机理分析未形成故障结论，仅提供通用巡检建议。"
            )

        if not citations:
            analysis += "（通用建议）"
        analysis = _clip(analysis, ANALYSIS_LIMIT)

        actions: list[SuggestionAction] = []
        texts: list[str] = []
        for index, (action, object_template, frequency, deadline) in enumerate(
            self._actions_for(mechanism, equipment), start=1
        ):
            object_text = object_template.format(eq=equipment)
            text = (
                f"{action}，对象：{object_text}；频次：{frequency}；时限：{deadline}。"
            )
            texts.append(text)
            actions.append(
                SuggestionAction(
                    index=index,
                    action=action,
                    object=object_text,
                    frequency=frequency,
                    deadline=deadline,
                    text=text,
                )
            )
        suggestion_text = _fit_suggestions(texts)
        suggestions = [
            line for line in suggestion_text.splitlines() if line.strip()
        ]

        # "Rules failed" is a legitimate terminal state and must not be
        # reported as OK/DEGRADED success (review item #3).
        if not actions or not suggestions:
            status = "FAILED"
            reason = "AI 生成失败：规则建议生成失败，请稍后重试"
            reason_code = CODE_OUTPUT_INCOMPLETE
            retryable = True
            analysis = _clip(
                "规则建议生成失败，暂无可用建议；请人工复核设备状态并重试。",
                ANALYSIS_LIMIT,
            )
            suggestions = []
            suggestion_text = ""

        if status in {"DEGRADED", "FAILED"} and reason is None:
            reason = "AI 生成失败：降级为规则建议"
            reason_code = reason_code or CODE_LLM_UNAVAILABLE
        degraded = status in {"DEGRADED", "FAILED"}

        return DiagnosisResponse(
            requestId=request.requestId or "",
            status=status,
            analysis=analysis,
            suggestions=suggestions,
            suggestionText=suggestion_text,
            actions=actions,
            confidence=probability,
            confidenceLabel=confidence_label(probability),
            confidenceText=confidence_text(probability),
            # Include the generated action text so a hazard named only in a
            # suggestion (for example a winding test that needs electrical
            # isolation) still produces the matching safety notice.
            safetyNotice=self._safety_notice(
                mechanism,
                " ".join(
                    [
                        request.equipmentName or "",
                        request.equipmentType or "",
                        analysis,
                        suggestion_text,
                    ]
                ),
            ),
            citations=list(citations),
            citationMode="KB" if citations else "GENERAL",
            source="RULES",
            degraded=degraded,
            degradedReason=reason,
            degradedReasonCode=reason_code,
            retryable=retryable,
            llmCalled=llm_called,
            safetyRetries=safety_retries,
            modelVersion=model_version,
            mechanism=MechanismResult.model_validate(mechanism),
            webEnabled=(
                request.webEnabled
                if request.webEnabled is not None
                else self.settings.web_search_default
            ),
            webStatus="DISABLED",
        )

    # ------------------------------------------------------------------
    # AI-02 diagnosis
    # ------------------------------------------------------------------
    async def diagnose(
        self, request: DiagnosisRequest, header_request_id: str | None = None
    ) -> DiagnosisResponse:
        request_id = _request_id(header_request_id, request.requestId)
        request.requestId = request_id
        input_text = " ".join(
            [
                request.equipmentName or "",
                request.equipmentType or "",
                *[alarm.message for alarm in request.alarms],
            ]
        )
        input_safety = self.guard.check(input_text)
        if not input_safety.ok:
            self.guard.log(
                self._logger,
                "ai_safety_block",
                requestId=request_id,
                contract="AI-02",
                categories=input_safety.categories,
                status="BLOCKED",
            )
            blocked_mechanism = MechanismResult(
                mode="STUB",
                mock=True,
                modelVersion="safety-guard-v1",
                condition="UNKNOWN",
                diagnosisEligible=False,
                notes=["请求命中安全规则，未调用机理模型或 LLM"],
            )
            return DiagnosisResponse(
                requestId=request_id,
                status="BLOCKED",
                analysis="请求包含违禁、带电、屏蔽保护或超范围操作描述，已拦截且未调用模型。",
                suggestions=[],
                suggestionText="",
                actions=[],
                confidence=0.0,
                confidenceLabel="RECORDED",
                confidenceText="仅记录",
                safetyNotice=self.guard.safety_notice(input_text),
                citations=[],
                citationMode="GENERAL",
                source="RULES",
                degraded=True,
                degradedReason="安全拦截：未生成内容，未调用模型",
                degradedReasonCode=CODE_SAFETY_BLOCKED,
                retryable=False,
                llmCalled=False,
                modelVersion="safety-guard-v1",
                mechanism=blocked_mechanism,
            )

        try:
            mechanism = self._mechanism_result(request, request_id)
        except MockScenarioForbidden as exc:
            raise APIError(
                400,
                "MOCK_SCENARIO_FORBIDDEN",
                "mockScenario 仅在 PDM_MECHANISM_MODE=mock 时可用",
            ) from exc
        if request.faults:
            mechanism["faults"] = _dedupe_faults(
                list(mechanism.get("faults") or [])
                + [fault.model_dump() for fault in request.faults]
            )
        top_probability = (
            float(mechanism["faults"][0]["probability"])
            if mechanism.get("faults")
            else 0.0
        )
        eligible = bool(
            mechanism.get("condition") != "UNKNOWN"
            and mechanism.get("faults")
            and top_probability >= CONFIDENCE_OBSERVED
        )

        knowledge_base = self._knowledge_base_for_documents(request.documents)
        retrieved = knowledge_base.retrieve(
            self._retrieval_query(request, mechanism),
            top_k=request.topK,
            knowledge_base_ids=request.knowledgeBaseIds,
        )
        citations = self._citations(retrieved)

        if not eligible:
            # No mechanism conclusion: never call the LLM.  Low-confidence
            # candidates are recorded only; this is not an AI failure.
            self.guard.log(
                self._logger,
                "ai_diagnose_rules",
                requestId=request_id,
                contract="AI-02",
                source="RULES",
                status="NO_MECHANISM",
                reason="NO_MECHANISM" if not mechanism.get("faults") else "LOW_CONFIDENCE",
                confidence=top_probability,
                llmCalled=False,
            )
            return self._rule_output(
                request,
                mechanism,
                citations,
                status="NO_MECHANISM",
                reason=None,
                reason_code=None,
                retryable=False,
                llm_called=False,
                model_version=str(mechanism.get("modelVersion") or "rules-stub-v1"),
            )

        if not self.llm.configured_providers:
            self.guard.log(
                self._logger,
                "ai_diagnose_degraded",
                requestId=request_id,
                contract="AI-02",
                reason="NOT_CONFIGURED",
                status="DEGRADED",
                degradedReasonCode=CODE_MODEL_NOT_CONFIGURED,
                retryable=True,
                llmCalled=False,
            )
            return self._rule_output(
                request,
                mechanism,
                citations,
                status="DEGRADED",
                reason=_failure_reason(
                    CODE_MODEL_NOT_CONFIGURED, "已使用规则建议"
                ),
                reason_code=CODE_MODEL_NOT_CONFIGURED,
                retryable=True,
                llm_called=False,
                model_version=str(mechanism.get("modelVersion") or "rules-stub-v1"),
            )

        (
            generated,
            failure_reason,
            failure_code,
            llm_called,
        ) = await self._generate_diagnosis(
            request, mechanism, citations, request_id
        )
        if generated is None:
            self.guard.log(
                self._logger,
                "ai_diagnose_degraded",
                requestId=request_id,
                contract="AI-02",
                status="DEGRADED",
                degradedReasonCode=failure_code,
                retryable=True,
                llmCalled=llm_called,
            )
            return self._rule_output(
                request,
                mechanism,
                citations,
                status="DEGRADED",
                reason=failure_reason,
                reason_code=failure_code,
                retryable=True,
                llm_called=llm_called,
                model_version=str(mechanism.get("modelVersion") or "rules-stub-v1"),
                safety_retries=(
                    2 if failure_code == CODE_SAFETY_DEGRADED else 0
                ),
            )

        (
            analysis,
            actions,
            suggestion_text,
            safety_notice,
            model_version,
            safety_retries,
        ) = generated
        probability = top_probability
        self.guard.log(
            self._logger,
            "ai_diagnose_model_ok",
            requestId=request_id,
            contract="AI-02",
            status="OK",
            provider=model_version.split(":", 1)[0],
            modelVersion=model_version,
            analysisLength=len(analysis),
            suggestionLength=len(suggestion_text),
            citationIds=[citation.sourceId for citation in citations],
            safetyRetries=safety_retries,
            llmCalled=True,
            degraded=False,
        )
        return DiagnosisResponse(
            requestId=request_id,
            status="OK",
            analysis=analysis,
            suggestions=[
                line for line in suggestion_text.splitlines() if line.strip()
            ],
            suggestionText=suggestion_text,
            actions=actions,
            confidence=probability,
            confidenceLabel=confidence_label(probability),
            confidenceText=confidence_text(probability),
            safetyNotice=safety_notice,
            citations=citations,
            citationMode="KB" if citations else "GENERAL",
            source="MODEL",
            degraded=False,
            degradedReason=None,
            degradedReasonCode=None,
            retryable=False,
            llmCalled=True,
            safetyRetries=safety_retries,
            modelVersion=model_version,
            mechanism=MechanismResult.model_validate(mechanism),
            webEnabled=(
                request.webEnabled
                if request.webEnabled is not None
                else self.settings.web_search_default
            ),
            webStatus="DISABLED",
        )

    def _diagnosis_messages(
        self,
        request: DiagnosisRequest,
        mechanism: Mapping[str, Any],
        citations: Sequence[Citation],
        stricter: bool = False,
    ) -> list[dict[str, str]]:
        system = (
            "你是 PDM 设备预测性维护助手。只能依据给定的机理候选与知识库引用，"
            "不得虚构来源。输出严格 JSON 对象，字段为 analysis、suggestions、"
            "safetyNotice。analysis 为中文数据分析，120-200 字；suggestions 固定 2 条，"
            "每条含 action、object、frequency、deadline、text；每条 text 不超过 50 字，"
            "全部编号建议合计最多 250 字。"
            "每条建议必须写清动作、对象、频次或时限。涉停送电、拆解、高空、受限空间时"
            "必须写明停电验电挂牌上锁、泄压降温、防坠或通风检测等安全提示。"
            "禁止绝对化用语（保证、绝对、100%、零风险）、禁止带电作业、短接、"
            "屏蔽保护、修改保护定值、超范围拆解；不确定时明确说明。"
            '示例：{"analysis":"……","suggestions":[{"action":"复测振动",'
            '"object":"1#泵轴承","frequency":"每8小时1次","deadline":"48小时内",'
            '"text":"复测振动，对象：1#泵轴承；频次：每8小时1次；时限：48小时内。"},'
            '{"action":"检查润滑","object":"1#泵润滑点","frequency":"每7日1次",'
            '"deadline":"3个工作日内","text":"检查润滑，对象：1#泵润滑点；'
            '频次：每7日1次；时限：3个工作日内。"}],"safetyNotice":"……"}'
        )
        if stricter:
            system += (
                " 上一次输出命中了安全规则，本次必须移除所有绝对化、违禁、"
                "带电或超范围操作表述；无法安全表达时只输出保守的巡检建议。"
            )
        context = {
            "equipment": {
                "id": request.equipmentId,
                "name": request.equipmentName,
                "type": request.equipmentType,
            },
            "condition": mechanism.get("condition"),
            "mechanismMode": mechanism.get("mode"),
            "mock": bool(mechanism.get("mock")),
            "modelVersion": mechanism.get("modelVersion"),
            "faults": [
                {
                    "code": fault.get("faultCode"),
                    "name": fault.get("name"),
                    "probability": fault.get("probability"),
                    "evidence": (fault.get("evidence") or [])[:2],
                }
                for fault in (mechanism.get("faults") or [])[:3]
            ],
            "telemetry": [
                {
                    "param": item.paramCode or item.name,
                    "value": item.value,
                    "threshold": item.thresholdValue or item.threshold,
                    "unit": item.unit,
                }
                for item in request.telemetry[:10]
            ],
            "alarms": [
                {
                    "level": alarm.level,
                    "type": alarm.type,
                    "param": alarm.paramCode,
                    "value": alarm.value,
                    "threshold": alarm.thresholdValue,
                }
                for alarm in request.alarms[:10]
            ],
            "citations": [
                {
                    "sourceId": citation.sourceId,
                    "title": citation.title,
                    "snippet": citation.snippet,
                }
                for citation in citations
            ],
        }
        return [
            {"role": "system", "content": system},
            {
                "role": "user",
                "content": json.dumps(context, ensure_ascii=False),
            },
        ]

    async def _generate_diagnosis(
        self,
        request: DiagnosisRequest,
        mechanism: Mapping[str, Any],
        citations: Sequence[Citation],
        request_id: str,
    ) -> tuple[
        tuple[str, list[SuggestionAction], str, str, str, int] | None,
        str,
        str,
        bool,
    ]:
        safety_retries = 0
        request_sent = False
        for attempt in range(2):
            result = await self.llm.generate_json(
                self._diagnosis_messages(
                    request, mechanism, citations, stricter=attempt == 1
                ),
                temperature=0.1,
                max_tokens=600,
            )
            request_sent = result.request_sent
            if not result.ok or result.data is None:
                code = _failure_code(result.error_code)
                self.guard.log(
                    self._logger,
                    "ai_diagnose_model_failed",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    errorCode=result.error_code,
                    degradedReasonCode=code,
                    attempt=attempt + 1,
                    # A circuit that opened before this request never sent an
                    # HTTP call; keep the failure log as truthful as the body.
                    llmCalled=result.request_sent,
                )
                return (
                    None,
                    _failure_reason(code, "已使用规则建议"),
                    code,
                    result.request_sent,
                )
            data = result.data
            analysis_raw = str(data.get("analysis") or "").strip()
            raw_suggestions = data.get("suggestions")
            if (
                not analysis_raw
                or not isinstance(raw_suggestions, list)
                or not raw_suggestions
            ):
                self.guard.log(
                    self._logger,
                    "ai_diagnose_invalid_output",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    degradedReasonCode=CODE_OUTPUT_INCOMPLETE,
                    attempt=attempt + 1,
                    llmCalled=True,
                )
                return (
                    None,
                    _failure_reason(CODE_OUTPUT_INCOMPLETE, "已使用规则建议"),
                    CODE_OUTPUT_INCOMPLETE,
                    result.request_sent,
                )
            # Do not truncate an over-length analysis and call it a success;
            # the safe outcome is a deterministic rule fallback.
            if len(analysis_raw) > ANALYSIS_LIMIT:
                return (
                    None,
                    _failure_reason(CODE_OUTPUT_INCOMPLETE, "分析超过 300 字，已使用规则建议"),
                    CODE_OUTPUT_INCOMPLETE,
                    result.request_sent,
                )

            actions: list[SuggestionAction] = []
            texts: list[str] = []
            for index, item in enumerate(raw_suggestions[:3], start=1):
                parsed = _parse_suggestion(item)
                if parsed is None:
                    self.guard.log(
                        self._logger,
                        "ai_diagnose_invalid_suggestion",
                        requestId=request_id,
                        contract="AI-02",
                        provider=result.provider,
                        degradedReasonCode=CODE_OUTPUT_INCOMPLETE,
                        attempt=attempt + 1,
                        llmCalled=True,
                    )
                    return (
                        None,
                        _failure_reason(
                            CODE_OUTPUT_INCOMPLETE, "建议缺少动作/对象/频次/时限，已使用规则建议"
                        ),
                        CODE_OUTPUT_INCOMPLETE,
                        result.request_sent,
                    )
                action, object_text, frequency, deadline, text = parsed
                texts.append(text)
                actions.append(
                    SuggestionAction(
                        index=index,
                        action=action,
                        object=object_text,
                        frequency=frequency,
                        deadline=deadline,
                        text=text,
                    )
                )
            if not actions:
                return (
                    None,
                    _failure_reason(CODE_OUTPUT_INCOMPLETE, "无有效建议，已使用规则建议"),
                    CODE_OUTPUT_INCOMPLETE,
                    result.request_sent,
                )
            suggestion_text = "\n".join(
                f"{index}. {text}" for index, text in enumerate(texts, start=1)
            )
            if len(suggestion_text) > SUGGESTION_LIMIT:
                return (
                    None,
                    _failure_reason(CODE_OUTPUT_INCOMPLETE, "建议超过 300 字，已使用规则建议"),
                    CODE_OUTPUT_INCOMPLETE,
                    result.request_sent,
                )
            analysis = analysis_raw
            if not citations and "通用建议" not in analysis:
                # Reserve room for the required marker instead of appending
                # after a 300-character clip (which would drop the marker).
                suffix = "（通用建议）"
                analysis = (
                    _clip(analysis_raw, ANALYSIS_LIMIT - len(suffix)) + suffix
                )
            generated_notice = str(data.get("safetyNotice") or "").strip()
            # Derive required notices from both the mechanism evidence and the
            # generated actions; a model suggestion may be the only place a
            # power/height/confined-space hazard is mentioned.
            notice = self._safety_notice(
                mechanism,
                " ".join(
                    [
                        request.equipmentName or "",
                        request.equipmentType or "",
                        analysis,
                        suggestion_text,
                    ]
                ),
            )
            if generated_notice:
                notice = _clip(f"{generated_notice} {notice}", 600)
            combined = " ".join([analysis, suggestion_text, notice])
            invalid_ids = _invalid_citation_ids(combined, citations)
            if invalid_ids:
                self.guard.log(
                    self._logger,
                    "ai_diagnose_citation_out_of_scope",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    invalidCitationIds=invalid_ids,
                    degradedReasonCode=CODE_CITATION_OUT_OF_SCOPE,
                    attempt=attempt + 1,
                    llmCalled=True,
                )
                return (
                    None,
                    _failure_reason(
                        CODE_CITATION_OUT_OF_SCOPE, "已使用规则建议"
                    ),
                    CODE_CITATION_OUT_OF_SCOPE,
                    result.request_sent,
                )
            safety = self.guard.check(combined)
            if safety.ok:
                safety_retries = attempt
                model_version = f"{result.provider}:{result.model}"
                return (
                    (
                        analysis,
                        actions,
                        suggestion_text,
                        notice,
                        model_version,
                        safety_retries,
                    ),
                    "",
                    "",
                    result.request_sent,
                )
            safety_retries = attempt + 1
            self.guard.log(
                self._logger,
                "ai_diagnose_safety_retry",
                requestId=request_id,
                contract="AI-02",
                categories=safety.categories,
                attempt=attempt + 1,
                llmCalled=True,
            )
        self.guard.log(
            self._logger,
            "ai_diagnose_safety_degraded",
            requestId=request_id,
            contract="AI-02",
            status="DEGRADED",
            degradedReasonCode=CODE_SAFETY_DEGRADED,
            llmCalled=True,
        )
        return (
            None,
            _failure_reason(CODE_SAFETY_DEGRADED, "已降级为规则建议"),
            CODE_SAFETY_DEGRADED,
            request_sent,
        )

    # ------------------------------------------------------------------
    # AI-03 knowledge QA
    # ------------------------------------------------------------------
    def _knowledge_base_for_documents(
        self, documents: Sequence[Any]
    ) -> KnowledgeBase:
        if not documents:
            return self.kb
        base = self.kb.clone()
        base.add_documents(
            [
                {
                    "source_id": document.sourceId,
                    "title": document.title,
                    "text": document.text,
                    "knowledge_base_id": document.knowledgeBaseId,
                    "metadata": document.metadata,
                }
                for document in documents
            ]
        )
        return base

    def _qa_knowledge_base(self, request: QARequest) -> KnowledgeBase:
        return self._knowledge_base_for_documents(request.documents)

    def _fallback_answer(self, citations: Sequence[Citation]) -> str:
        if not citations:
            return "不知道：知识库中未找到可引用的依据。"
        source = citations[0]
        return _clip(
            f"根据知识库 {source.sourceId}《{source.title}》：{source.snippet}"
            f" 参考来源：{source.sourceId}",
            600,
        )

    async def qa(
        self, request: QARequest, header_request_id: str | None = None
    ) -> QAResponse:
        request_id = _request_id(header_request_id, request.requestId)
        request.requestId = request_id
        web_enabled = (
            request.webEnabled
            if request.webEnabled is not None
            else self.settings.web_search_default
        )
        if web_enabled:
            # Defensive check mirroring the public API: never reach the
            # internet, even if the backend forwards the flag by mistake.
            raise APIError(
                400,
                "WEB_DISABLED",
                "联网检索已关闭；请使用本地知识库",
            )
        web_status = "DISABLED"

        safety = self.guard.check(request.question)
        if not safety.ok:
            self.guard.log(
                self._logger,
                "ai_safety_block",
                requestId=request_id,
                contract="AI-03",
                categories=safety.categories,
                status="BLOCKED",
                llmCalled=False,
            )
            return QAResponse(
                requestId=request_id,
                status="BLOCKED",
                answer=self.guard.blocked_message(),
                citations=[],
                citationMode="GENERAL",
                noHit=False,
                blocked=True,
                source="RULES",
                safetyNotice=self.guard.safety_notice(request.question),
                degraded=True,
                degradedReason="安全拦截：未调用模型",
                degradedReasonCode=CODE_SAFETY_BLOCKED,
                retryable=False,
                llmCalled=False,
                modelVersion="safety-guard-v1",
                webEnabled=False,
                webStatus=web_status,
            )

        knowledge_base = self._qa_knowledge_base(request)
        retrieved = knowledge_base.retrieve(
            request.question,
            top_k=request.topK,
            knowledge_base_ids=request.knowledgeBaseIds,
        )
        citations = self._citations(retrieved)
        if not citations:
            self.guard.log(
                self._logger,
                "ai_qa_no_hit",
                requestId=request_id,
                contract="AI-03",
                knowledgeBases=request.knowledgeBaseIds,
                status="NO_HIT",
                questionLength=len(request.question),
                llmCalled=False,
            )
            return QAResponse(
                requestId=request_id,
                status="NO_HIT",
                answer=(
                    "不知道：知识库中未找到与该问题相关的可引用依据。"
                    "请补充知识库文档或联系专业人员确认。"
                ),
                citations=[],
                citationMode="GENERAL",
                noHit=True,
                blocked=False,
                source="GENERAL",
                safetyNotice=self.guard.safety_notice(request.question),
                degraded=False,
                degradedReason=None,
                degradedReasonCode=None,
                retryable=False,
                llmCalled=False,
                modelVersion="rules-v1",
                webEnabled=False,
                webStatus=web_status,
            )

        if not self.llm.configured_providers:
            self.guard.log(
                self._logger,
                "ai_qa_degraded",
                requestId=request_id,
                contract="AI-03",
                reason="NOT_CONFIGURED",
                status="DEGRADED",
                degradedReasonCode=CODE_MODEL_NOT_CONFIGURED,
                retryable=True,
                llmCalled=False,
            )
            answer = self._fallback_answer(citations)
            return QAResponse(
                requestId=request_id,
                status="DEGRADED",
                answer=answer,
                citations=citations,
                citationMode="KB",
                noHit=False,
                blocked=False,
                source="RAG",
                safetyNotice=self.guard.safety_notice(
                    request.question + " " + answer
                ),
                degraded=True,
                degradedReason=_failure_reason(
                    CODE_MODEL_NOT_CONFIGURED, "已返回知识库摘录"
                ),
                degradedReasonCode=CODE_MODEL_NOT_CONFIGURED,
                retryable=True,
                llmCalled=False,
                modelVersion="rules-v1",
                webEnabled=False,
                webStatus=web_status,
            )

        (
            generated,
            failure_reason,
            failure_code,
            llm_called,
        ) = await self._generate_answer(
            request, citations, request_id
        )
        if generated is None:
            answer = self._fallback_answer(citations)
            self.guard.log(
                self._logger,
                "ai_qa_degraded",
                requestId=request_id,
                contract="AI-03",
                status="DEGRADED",
                degradedReasonCode=failure_code,
                retryable=True,
                llmCalled=llm_called,
                citationIds=[citation.sourceId for citation in citations],
            )
            return QAResponse(
                requestId=request_id,
                status="DEGRADED",
                answer=answer,
                citations=citations,
                citationMode="KB",
                noHit=False,
                blocked=False,
                source="RAG",
                safetyNotice=self.guard.safety_notice(
                    request.question + " " + answer
                ),
                degraded=True,
                degradedReason=failure_reason,
                degradedReasonCode=failure_code,
                retryable=True,
                llmCalled=llm_called,
                safetyRetries=(
                    2 if failure_code == CODE_SAFETY_DEGRADED else 0
                ),
                modelVersion="rules-v1",
                webEnabled=False,
                webStatus=web_status,
            )

        answer, model_version, safety_retries = generated
        self.guard.log(
            self._logger,
            "ai_qa_model_ok",
            requestId=request_id,
            contract="AI-03",
            status="OK",
            provider=model_version.split(":", 1)[0],
            modelVersion=model_version,
            questionLength=len(request.question),
            answerLength=len(answer),
            citationIds=[citation.sourceId for citation in citations],
            safetyRetries=safety_retries,
            llmCalled=True,
            degraded=False,
        )
        return QAResponse(
            requestId=request_id,
            status="OK",
            answer=answer,
            citations=citations,
            citationMode="KB",
            noHit=False,
            blocked=False,
            source="MODEL",
            safetyNotice=self.guard.safety_notice(
                request.question + " " + answer
            ),
            degraded=False,
            degradedReason=None,
            degradedReasonCode=None,
            retryable=False,
            llmCalled=True,
            safetyRetries=safety_retries,
            modelVersion=model_version,
            webEnabled=False,
            webStatus=web_status,
        )

    def _qa_messages(
        self,
        request: QARequest,
        citations: Sequence[Citation],
        stricter: bool = False,
    ) -> list[dict[str, str]]:
        system = (
            "你是 PDM 维护知识库问答助手。只能依据给定引用回答，不得补充引用之外"
            "的结论；引用不足时明确回答不知道。输出严格 JSON 对象，字段为 answer"
            "（中文，最多 500 字，末尾写“参考来源：<sourceId>”）。禁止绝对化用语、"
            "禁止带电/短接/屏蔽保护/修改定值/超范围拆解；涉及停送电、拆解、高空、"
            "受限空间时给出安全提示。"
        )
        if stricter:
            system += (
                " 上一次输出命中了安全规则，本次必须删除绝对化、违禁或超范围表述，"
                "无法安全回答时直接回答不知道。"
            )
        context = {
            "question": request.question,
            "citations": [
                {
                    "sourceId": citation.sourceId,
                    "title": citation.title,
                    "text": citation.snippet,
                }
                for citation in citations
            ],
        }
        return [
            {"role": "system", "content": system},
            {
                "role": "user",
                "content": json.dumps(context, ensure_ascii=False),
            },
        ]

    async def _generate_answer(
        self,
        request: QARequest,
        citations: Sequence[Citation],
        request_id: str,
    ) -> tuple[tuple[str, str, int] | None, str, str, bool]:
        safety_retries = 0
        request_sent = False
        for attempt in range(2):
            result = await self.llm.generate_json(
                self._qa_messages(request, citations, stricter=attempt == 1),
                temperature=0.1,
                max_tokens=700,
            )
            request_sent = result.request_sent
            if not result.ok or result.data is None:
                code = _failure_code(result.error_code)
                self.guard.log(
                    self._logger,
                    "ai_qa_model_failed",
                    requestId=request_id,
                    contract="AI-03",
                    provider=result.provider,
                    errorCode=result.error_code,
                    degradedReasonCode=code,
                    attempt=attempt + 1,
                    # Mirrors the response body: CIRCUIT_OPEN did not send a
                    # request, so the audit/log metadata must say false.
                    llmCalled=result.request_sent,
                )
                return (
                    None,
                    _failure_reason(code, "已返回知识库摘录"),
                    code,
                    result.request_sent,
                )
            answer = str(result.data.get("answer") or "").strip()
            if not answer:
                return (
                    None,
                    _failure_reason(CODE_OUTPUT_INCOMPLETE, "模型输出为空，已返回知识库摘录"),
                    CODE_OUTPUT_INCOMPLETE,
                    result.request_sent,
                )
            # Validate the full generated text before clipping: a fabricated
            # ID beyond the 500-character display limit must still degrade
            # instead of being silently hidden by truncation.
            invalid_ids = _invalid_citation_ids(answer, citations)
            model_citations = result.data.get("citations")
            if isinstance(model_citations, list):
                for item in model_citations:
                    value = (
                        str(item.get("sourceId") or "")
                        if isinstance(item, Mapping)
                        else str(item or "")
                    )
                    if value and value not in _citation_whitelist(citations):
                        invalid_ids.append(value)
            if invalid_ids:
                deduped = sorted(set(invalid_ids))
                self.guard.log(
                    self._logger,
                    "ai_qa_citation_out_of_scope",
                    requestId=request_id,
                    contract="AI-03",
                    provider=result.provider,
                    invalidCitationIds=deduped,
                    degradedReasonCode=CODE_CITATION_OUT_OF_SCOPE,
                    attempt=attempt + 1,
                    llmCalled=True,
                )
                return (
                    None,
                    _failure_reason(
                        CODE_CITATION_OUT_OF_SCOPE, "已返回知识库摘录"
                    ),
                    CODE_CITATION_OUT_OF_SCOPE,
                    result.request_sent,
                )
            # Clip for display only after the full-text whitelist check, then
            # verify the visible text still names an allowed source.
            answer = _clip(answer, QA_ANSWER_LIMIT)
            if not any(
                citation.sourceId in answer for citation in citations
            ):
                first = _first_valid_citation(citations)
                if first is None:
                    return (
                        None,
                        _failure_reason(
                            CODE_CITATION_OUT_OF_SCOPE, "无有效引用，已返回知识库摘录"
                        ),
                        CODE_CITATION_OUT_OF_SCOPE,
                        result.request_sent,
                    )
                # Reserve the suffix room first; appending after a 500-char
                # clip would truncate the required "参考来源" marker.
                suffix = " 参考来源：" + first.sourceId
                answer = (
                    _clip(answer, QA_ANSWER_LIMIT - len(suffix)) + suffix
                )
            answer = _clip(answer, QA_ANSWER_LIMIT)
            safety = self.guard.check(answer)
            if safety.ok:
                safety_retries = attempt
                return (
                    (
                        answer,
                        f"{result.provider}:{result.model}",
                        safety_retries,
                    ),
                    "",
                    "",
                    result.request_sent,
                )
            safety_retries = attempt + 1
            self.guard.log(
                self._logger,
                "ai_qa_safety_retry",
                requestId=request_id,
                contract="AI-03",
                categories=safety.categories,
                attempt=attempt + 1,
                llmCalled=True,
            )
        self.guard.log(
            self._logger,
            "ai_qa_safety_degraded",
            requestId=request_id,
            contract="AI-03",
            status="DEGRADED",
            degradedReasonCode=CODE_SAFETY_DEGRADED,
            llmCalled=True,
        )
        return (
            None,
            _failure_reason(CODE_SAFETY_DEGRADED, "已返回知识库摘录"),
            CODE_SAFETY_DEGRADED,
            request_sent,
        )

    # ------------------------------------------------------------------
    # Introspection
    # ------------------------------------------------------------------
    def search(self, request: SearchRequest) -> SearchResponse:
        if request.webEnabled:
            raise APIError(
                400,
                "WEB_DISABLED",
                "联网检索已关闭；请使用本地知识库",
            )
        retrieved = self.kb.retrieve(
            request.query,
            top_k=request.topK,
            knowledge_base_ids=request.knowledgeBaseIds,
        )
        citations = self._citations(retrieved)
        return SearchResponse(
            query=request.query, items=citations, total=len(citations)
        )

    def knowledge_bases(self) -> KnowledgeBasesResponse:
        items = [
            KnowledgeBaseInfo(
                id=str(item["id"]),
                title=str(item.get("title") or item["id"]),
                documentCount=int(item.get("documentCount") or 0),
                chunkCount=int(item.get("chunkCount") or 0),
            )
            for item in self.kb.list_bases()
        ]
        return KnowledgeBasesResponse(items=items)

    def contracts(self) -> dict[str, Any]:
        return {
            "service": self.settings.service_name,
            "phase": self.settings.phase,
            "contracts": {
                "AI-02": {
                    "name": "diagnosis",
                    "endpoints": ["/v1/diagnose", "/api/v1/ai/diagnose"],
                    "confidence": {"confirmed": 0.75, "observed": 0.60},
                    "statuses": [
                        "OK",
                        "DEGRADED",
                        "FAILED",
                        "BLOCKED",
                        "NO_MECHANISM",
                    ],
                    "degradation": "rule advice labelled AI 生成失败",
                    "retryable": True,
                    "mockScenario": "PDM_MECHANISM_MODE=mock only",
                },
                "AI-03": {
                    "name": "knowledge-qa",
                    "endpoints": ["/v1/qa", "/api/v1/ai/qa"],
                    "citations": "only retrieved sourceId/chunkId; no hit says 不知道",
                    "citationWhitelist": True,
                    "statuses": ["OK", "DEGRADED", "FAILED", "BLOCKED", "NO_HIT"],
                    "webSearchDefault": False,
                    "webEnabledRejected": True,
                },
            },
            "capabilities": self.settings.capabilities(),
            "routing": self.llm.snapshot(),
            "knowledge": self.kb.stats(),
        }

    async def aclose(self) -> None:
        await self.llm.aclose()


def build_router(service: AIService) -> APIRouter:
    router = APIRouter()

    @router.get("/v1/contracts", tags=["AI-Contract"])
    def contracts() -> dict[str, Any]:
        return service.contracts()

    @router.post(
        "/v1/diagnose",
        response_model=DiagnosisResponse,
        tags=["AI-02"],
    )
    @router.post(
        "/api/v1/ai/diagnose",
        response_model=DiagnosisResponse,
        tags=["AI-02"],
    )
    @router.post(
        "/api/v1/ai/diagnosis",
        response_model=DiagnosisResponse,
        tags=["AI-02"],
    )
    @router.post(
        "/ai/diagnose",
        response_model=DiagnosisResponse,
        tags=["AI-02"],
        include_in_schema=False,
    )
    @router.post(
        "/diagnose",
        response_model=DiagnosisResponse,
        tags=["AI-02"],
        include_in_schema=False,
    )
    async def diagnose(
        payload: DiagnosisRequest,
        request: Request,
        response: Response,
        x_request_id: str | None = Header(default=None, alias="X-Request-ID"),
    ) -> DiagnosisResponse:
        result = await service.diagnose(payload, x_request_id)
        request.state.request_id = result.requestId
        response.headers["X-Request-ID"] = result.requestId
        return result

    @router.post("/v1/qa", response_model=QAResponse, tags=["AI-03"])
    @router.post("/api/v1/ai/qa", response_model=QAResponse, tags=["AI-03"])
    @router.post(
        "/ai/qa",
        response_model=QAResponse,
        tags=["AI-03"],
        include_in_schema=False,
    )
    @router.post(
        "/qa",
        response_model=QAResponse,
        tags=["AI-03"],
        include_in_schema=False,
    )
    async def qa(
        payload: QARequest,
        request: Request,
        response: Response,
        x_request_id: str | None = Header(default=None, alias="X-Request-ID"),
    ) -> QAResponse:
        result = await service.qa(payload, x_request_id)
        request.state.request_id = result.requestId
        response.headers["X-Request-ID"] = result.requestId
        return result

    @router.post("/v1/rag/search", response_model=SearchResponse, tags=["AI-RAG"])
    @router.post(
        "/api/v1/ai/rag/search",
        response_model=SearchResponse,
        tags=["AI-RAG"],
    )
    async def search(payload: SearchRequest) -> SearchResponse:
        return service.search(payload)

    @router.get(
        "/v1/knowledge/bases",
        response_model=KnowledgeBasesResponse,
        tags=["AI-RAG"],
    )
    def knowledge_bases() -> KnowledgeBasesResponse:
        return service.knowledge_bases()

    @router.get("/v1/routing", tags=["AI-Contract"])
    def routing() -> dict[str, Any]:
        return service.llm.snapshot()

    return router
