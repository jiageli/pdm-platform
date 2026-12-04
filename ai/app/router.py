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

import asyncio
import json
import logging
import uuid
from typing import Any, Iterable, Mapping, Sequence

from fastapi import APIRouter, Header, Request, Response

from .config import Settings
from .llm import LLMRouter
from .mechanism import (
    CONFIDENCE_OBSERVED,
    MechanismAdapter,
    confidence_label,
    confidence_text,
)
from .rag import (
    DEFAULT_KNOWLEDGE_DIR,
    KnowledgeBase,
    OpenAIEmbeddingClient,
    default_knowledge_base,
)
from .safety import SafetyGuard
from .schemas import (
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
    import re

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
            self.kb = default_knowledge_base(directory, embedding)
        self.mechanism = mechanism_adapter or MechanismAdapter(
            self.settings.mechanism_service_url,
            self.settings.mechanism_timeout_seconds,
        )
        self.llm = llm_router or LLMRouter(self.settings)

    # ------------------------------------------------------------------
    # Shared helpers
    # ------------------------------------------------------------------
    def _citations(self, retrieved: Sequence[Any]) -> list[Citation]:
        return [
            Citation(
                sourceId=item.chunk.source_id,
                title=item.chunk.title,
                snippet=_snippet(item.chunk.text, SNIPPET_LIMIT),
                score=float(item.score),
                knowledgeBaseId=item.chunk.knowledge_base_id,
                chunkId=item.chunk.chunk_id,
                source="KB",
            )
            for item in retrieved
        ]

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
            if request.faults:
                normalized["faults"] = _dedupe_faults(
                    list(normalized.get("faults") or [])
                    + [fault.model_dump() for fault in request.faults]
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
        reason: str | None,
        degraded: bool,
        model_version: str,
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
            if mode in {"STUB", "STUB_FALLBACK"}:
                analysis += f"结论来自机理规则桩 {mechanism.get('modelVersion')}，非训练模型。"
            else:
                analysis += f"结论来自机理模型 {mechanism.get('modelVersion')}。"
        elif condition == "UNKNOWN":
            analysis = (
                "工况未知或不在 20/30/40Hz ±5% 范围内，仅展示数据，"
                "不进行故障推理；请补录工况后重新诊断。"
            )
        else:
            analysis = (
                f"工况 {condition}；未发现有效越限或告警证据，"
                "机理桩未形成故障结论，仅提供通用巡检建议。"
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

        status = "DEGRADED" if degraded else "OK"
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
            safetyNotice=self._safety_notice(
                mechanism,
                f"{request.equipmentName or ''} {request.equipmentType or ''}",
            ),
            citations=list(citations),
            citationMode="KB" if citations else "GENERAL",
            source="RULES",
            degraded=degraded,
            degradedReason=reason,
            safetyRetries=(
                2
                if reason and "安全规则二次命中" in reason
                else 0
            ),
            modelVersion=model_version,
            mechanism=MechanismResult.model_validate(mechanism),
            webEnabled=(
                request.webEnabled
                if request.webEnabled is not None
                else self.settings.web_search_default
            ),
            webStatus=(
                "NOT_CONFIGURED"
                if (
                    request.webEnabled
                    if request.webEnabled is not None
                    else self.settings.web_search_default
                )
                else "DISABLED"
            ),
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
                degradedReason="安全拦截：未生成内容",
                modelVersion="safety-guard-v1",
                mechanism=blocked_mechanism,
            )

        mechanism = self._mechanism_result(request, request_id)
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

        retrieved = self.kb.retrieve(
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
                reason="NO_MECHANISM" if not mechanism.get("faults") else "LOW_CONFIDENCE",
                confidence=top_probability,
            )
            return self._rule_output(
                request,
                mechanism,
                citations,
                reason=None,
                degraded=False,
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
            )
            return self._rule_output(
                request,
                mechanism,
                citations,
                reason="AI 生成失败：模型未配置，已使用规则建议",
                degraded=True,
                model_version=str(mechanism.get("modelVersion") or "rules-stub-v1"),
            )

        generated, failure_reason = await self._generate_diagnosis(
            request, mechanism, citations, request_id
        )
        if generated is None:
            return self._rule_output(
                request,
                mechanism,
                citations,
                reason=failure_reason,
                degraded=True,
                model_version=str(mechanism.get("modelVersion") or "rules-stub-v1"),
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
            safetyRetries=safety_retries,
            modelVersion=model_version,
            mechanism=MechanismResult.model_validate(mechanism),
            webEnabled=(
                request.webEnabled
                if request.webEnabled is not None
                else self.settings.web_search_default
            ),
            webStatus=(
                "NOT_CONFIGURED"
                if (
                    request.webEnabled
                    if request.webEnabled is not None
                    else self.settings.web_search_default
                )
                else "DISABLED"
            ),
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
            "safetyNotice。analysis 为中文数据分析，最多 300 字；suggestions 为 2-3 条，"
            "每条含 action、object、frequency、deadline、text，全部编号建议合计最多 300 字。"
            "每条建议必须写清动作、对象、频次或时限。涉停送电、拆解、高空、受限空间时"
            "必须写明停电验电挂牌上锁、泄压降温、防坠或通风检测等安全提示。"
            "禁止绝对化用语（保证、绝对、100%、零风险）、禁止带电作业、短接、"
            "屏蔽保护、修改保护定值、超范围拆解；不确定时明确说明。"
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
    ]:
        equipment = request.equipmentName or request.equipmentId or "设备"
        safety_retries = 0
        for attempt in range(2):
            result = await self.llm.generate_json(
                self._diagnosis_messages(
                    request, mechanism, citations, stricter=attempt == 1
                ),
                temperature=0.1,
                max_tokens=900,
            )
            if not result.ok or result.data is None:
                self.guard.log(
                    self._logger,
                    "ai_diagnose_model_failed",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    errorCode=result.error_code,
                    attempt=attempt + 1,
                )
                return (
                    None,
                    f"AI 生成失败：{result.error_code or 'MODEL_ERROR'}，已使用规则建议",
                )
            data = result.data
            analysis_raw = str(data.get("analysis") or "").strip()
            raw_suggestions = data.get("suggestions")
            if not analysis_raw or not isinstance(raw_suggestions, list) or not raw_suggestions:
                self.guard.log(
                    self._logger,
                    "ai_diagnose_invalid_output",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    attempt=attempt + 1,
                )
                return (
                    None,
                    "AI 生成失败：模型输出结构不可用，已使用规则建议",
                )

            actions: list[SuggestionAction] = []
            texts: list[str] = []
            for index, item in enumerate(raw_suggestions[:3], start=1):
                if isinstance(item, Mapping):
                    action = str(item.get("action") or "按建议执行").strip()
                    object_text = str(item.get("object") or equipment).strip()
                    frequency = str(item.get("frequency") or "按规程周期").strip()
                    deadline = str(item.get("deadline") or "按计划").strip()
                    text = str(item.get("text") or "").strip()
                else:
                    action = "按建议执行"
                    object_text = equipment
                    frequency = "按规程周期"
                    deadline = "按计划"
                    text = str(item).strip()
                if not text:
                    text = (
                        f"{action}，对象：{object_text}；频次：{frequency}；"
                        f"时限：{deadline}。"
                    )
                if not all(
                    marker in text
                    for marker in ("对象", "频次", "时限")
                ):
                    text = (
                        f"{action}，对象：{object_text}；频次：{frequency}；"
                        f"时限：{deadline}。"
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
            analysis = _clip(analysis_raw, ANALYSIS_LIMIT)
            if not citations:
                analysis = _clip(analysis + "（通用建议）", ANALYSIS_LIMIT)
            generated_notice = str(data.get("safetyNotice") or "").strip()
            notice = self._safety_notice(
                mechanism,
                f"{request.equipmentName or ''} {request.equipmentType or ''}",
            )
            if generated_notice:
                notice = _clip(f"{generated_notice} {notice}", 600)
            combined = " ".join([analysis, suggestion_text, notice])
            safety = self.guard.check(combined)
            if safety.ok:
                model_version = f"{result.provider}:{result.model}"
                self.guard.log(
                    self._logger,
                    "ai_diagnose_model_ok",
                    requestId=request_id,
                    contract="AI-02",
                    provider=result.provider,
                    attempt=attempt + 1,
                    safetyRetries=safety_retries,
                    degraded=False,
                )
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
                )
            safety_retries = attempt + 1
            self.guard.log(
                self._logger,
                "ai_diagnose_safety_retry",
                requestId=request_id,
                contract="AI-02",
                categories=safety.categories,
                attempt=attempt + 1,
            )
        self.guard.log(
            self._logger,
            "ai_diagnose_safety_degraded",
            requestId=request_id,
            contract="AI-02",
            status="DEGRADED",
        )
        return (
            None,
            "AI 生成失败：安全规则二次命中，已降级为规则建议",
        )

    # ------------------------------------------------------------------
    # AI-03 knowledge QA
    # ------------------------------------------------------------------
    def _qa_knowledge_base(self, request: QARequest) -> KnowledgeBase:
        if not request.documents:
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
                for document in request.documents
            ]
        )
        return base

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
        web_status = "NOT_CONFIGURED" if web_enabled else "DISABLED"

        safety = self.guard.check(request.question)
        if not safety.ok:
            self.guard.log(
                self._logger,
                "ai_safety_block",
                requestId=request_id,
                contract="AI-03",
                categories=safety.categories,
                status="BLOCKED",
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
                modelVersion="safety-guard-v1",
                webEnabled=web_enabled,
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
            )
            answer = (
                "不知道：知识库中未找到与该问题相关的可引用依据。"
                "请补充知识库文档或联系专业人员确认。"
            )
            if web_enabled:
                answer += " 联网检索未配置，未使用外部来源。"
            return QAResponse(
                requestId=request_id,
                status="NO_HIT",
                answer=answer,
                citations=[],
                citationMode="GENERAL",
                noHit=True,
                blocked=False,
                source="GENERAL",
                safetyNotice=self.guard.safety_notice(request.question),
                degraded=False,
                degradedReason=None,
                modelVersion="rules-v1",
                webEnabled=web_enabled,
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
                degradedReason="AI 生成失败：模型未配置，已返回知识库摘录",
                modelVersion="rules-v1",
                webEnabled=web_enabled,
                webStatus=web_status,
            )

        generated, failure_reason = await self._generate_answer(
            request, citations, request_id
        )
        if generated is None:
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
                degradedReason=failure_reason,
                safetyRetries=(
                    2 if "安全规则二次命中" in failure_reason else 0
                ),
                modelVersion="rules-v1",
                webEnabled=web_enabled,
                webStatus=web_status,
            )

        answer, model_version, safety_retries = generated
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
            safetyRetries=safety_retries,
            modelVersion=model_version,
            webEnabled=web_enabled,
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
    ) -> tuple[tuple[str, str, int] | None, str]:
        safety_retries = 0
        for attempt in range(2):
            result = await self.llm.generate_json(
                self._qa_messages(request, citations, stricter=attempt == 1),
                temperature=0.1,
                max_tokens=700,
            )
            if not result.ok or result.data is None:
                self.guard.log(
                    self._logger,
                    "ai_qa_model_failed",
                    requestId=request_id,
                    contract="AI-03",
                    provider=result.provider,
                    errorCode=result.error_code,
                    attempt=attempt + 1,
                )
                return (
                    None,
                    f"AI 生成失败：{result.error_code or 'MODEL_ERROR'}，已返回知识库摘录",
                )
            answer = str(result.data.get("answer") or "").strip()
            if not answer:
                return (
                    None,
                    "AI 生成失败：模型输出为空，已返回知识库摘录",
                )
            answer = _clip(answer, 500)
            if not any(
                citation.sourceId in answer for citation in citations
            ):
                answer = _clip(
                    answer + " 参考来源：" + citations[0].sourceId,
                    500,
                )
            safety = self.guard.check(answer)
            if safety.ok:
                self.guard.log(
                    self._logger,
                    "ai_qa_model_ok",
                    requestId=request_id,
                    contract="AI-03",
                    provider=result.provider,
                    attempt=attempt + 1,
                    safetyRetries=safety_retries,
                    degraded=False,
                )
                return (
                    (
                        answer,
                        f"{result.provider}:{result.model}",
                        safety_retries,
                    ),
                    "",
                )
            safety_retries = attempt + 1
            self.guard.log(
                self._logger,
                "ai_qa_safety_retry",
                requestId=request_id,
                contract="AI-03",
                categories=safety.categories,
                attempt=attempt + 1,
            )
        self.guard.log(
            self._logger,
            "ai_qa_safety_degraded",
            requestId=request_id,
            contract="AI-03",
            status="DEGRADED",
        )
        return (
            None,
            "AI 生成失败：安全规则二次命中，已返回知识库摘录",
        )

    # ------------------------------------------------------------------
    # Introspection
    # ------------------------------------------------------------------
    def search(self, request: SearchRequest) -> SearchResponse:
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
                    "degradation": "rule advice labelled AI 生成失败",
                },
                "AI-03": {
                    "name": "knowledge-qa",
                    "endpoints": ["/v1/qa", "/api/v1/ai/qa"],
                    "citations": "sourceId required; no hit says 不知道",
                    "webSearchDefault": False,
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
