"""Mechanism-model adapter and deterministic rule stub.

The service never trains or labels models.  If ``MODEL_SERVICE_URL`` is set
(``PDM_MODEL_SERVICE_URL`` is an alias) the adapter forwards a compact
observation payload over HTTP and normalizes the response.  Otherwise, or on
any upstream failure, it produces a deterministic threshold/confidence stub
and marks ``mode=STUB`` / ``STUB_FALLBACK`` plus ``modelVersion`` so callers
can never mistake a stub for a trained model.

Confidence policy (P1 requirement, also used by AI-02/AI-03):
    >= 0.75  CONFIRMED  (确认)
    >= 0.60  SUSPECTED  (疑似观察)
    <  0.60  RECORDED   (仅记录)
"""

from __future__ import annotations

import json
import math
import urllib.error
import urllib.request
from typing import Any, Iterable, Mapping

CONFIDENCE_CONFIRMED = 0.75
CONFIDENCE_OBSERVED = 0.60
STUB_VERSION = "rules-stub-v1"
VALID_MODES = {"stub", "mock", "remote"}

# Deterministic P1 contract fixtures.  They are only enabled when
# ``PDM_MECHANISM_MODE=mock`` and are always labelled ``mock=true`` so a test
# fixture can never be reported as a trained model result (C-14).
MOCK_SCENARIOS: dict[str, dict[str, Any]] = {
    "GEAR_TOOTH_082": {
        "faultCode": "GEAR_TOOTH_BREAKAGE",
        "name": "齿轮断齿",
        "probability": 0.82,
        "severity": "MEDIUM",
        "evidence": [
            "mock 夹具 GEAR_TOOTH_082：振动冲击特征对应齿轮断齿，置信度 0.82（仅契约测试）"
        ],
    },
    "GEAR_TOOTH_065": {
        "faultCode": "GEAR_TOOTH_BREAKAGE",
        "name": "齿轮断齿",
        "probability": 0.65,
        "severity": "LOW",
        "evidence": [
            "mock 夹具 GEAR_TOOTH_065：振动冲击特征对应齿轮断齿，置信度 0.65（仅契约测试）"
        ],
    },
    "GEAR_TOOTH_055": {
        "faultCode": "GEAR_TOOTH_BREAKAGE",
        "name": "齿轮断齿",
        "probability": 0.55,
        "severity": "LOW",
        "evidence": [
            "mock 夹具 GEAR_TOOTH_055：振动冲击特征对应齿轮断齿，置信度 0.55（仅契约测试）"
        ],
    },
}


class MockScenarioForbidden(ValueError):
    """Raised when a test fixture is supplied outside ``PDM_MECHANISM_MODE=mock``."""


def confidence_label(probability: float) -> str:
    try:
        value = float(probability)
    except (TypeError, ValueError):
        value = 0.0
    if value >= CONFIDENCE_CONFIRMED:
        return "CONFIRMED"
    if value >= CONFIDENCE_OBSERVED:
        return "SUSPECTED"
    return "RECORDED"


def confidence_text(probability: float) -> str:
    return {
        "CONFIRMED": "确认",
        "SUSPECTED": "疑似观察",
        "RECORDED": "仅记录",
    }[confidence_label(probability)]


def canonical_condition(value: Any) -> str:
    """Normalize ``30hz`` / ``30 Hz`` / ``30HZ`` to ``30HZ``."""
    if value is None:
        return "UNKNOWN"
    text = str(value).strip().upper().replace(" ", "")
    if not text:
        return "UNKNOWN"
    if text.endswith("HZ"):
        text = text[:-2]
    try:
        number = float(text)
    except ValueError:
        return "UNKNOWN"
    return match_condition(number)


def match_condition(speed_hz: Any) -> str:
    """Map a speed to 20/30/40 Hz with a +/-5% tolerance.

    Missing or out-of-band values become ``UNKNOWN``; they are displayed but
    never reasoned about (FR-01..05).
    """
    if speed_hz is None:
        return "UNKNOWN"
    try:
        speed = float(speed_hz)
    except (TypeError, ValueError):
        return "UNKNOWN"
    if not math.isfinite(speed):
        return "UNKNOWN"
    for target in (20.0, 30.0, 40.0):
        if abs(speed - target) <= target * 0.05 + 1e-9:
            return f"{int(target)}HZ"
    return "UNKNOWN"


def _as_float(value: Any) -> float | None:
    if value is None or isinstance(value, bool):
        return None
    try:
        number = float(value)
    except (TypeError, ValueError):
        return None
    return number if math.isfinite(number) else None


def _classify(param_code: Any, name: Any = None) -> str:
    text = f"{param_code or ''} {name or ''}".upper()
    if any(key in text for key in ("VIB", "振动", "振幅", "加速度")):
        return "VIBRATION"
    if any(key in text for key in ("TEMP", "TMP", "温度", "温升")):
        return "TEMPERATURE"
    if any(key in text for key in ("PRESS", "PRES", "压力", "压差")):
        return "PRESSURE"
    if any(key in text for key in ("CURR", "AMP", "电流")):
        return "CURRENT"
    if any(key in text for key in ("FLOW", "流量")):
        return "FLOW"
    if any(key in text for key in ("SPEED", "RPM", "转速")):
        return "SPEED"
    return "GENERIC"


_FAULT_TEMPLATES: dict[str, list[tuple[str, str, float]]] = {
    "VIBRATION": [
        ("BEARING_WEAR", "轴承磨损/点蚀", 1.00),
        ("MISALIGNMENT", "联轴器对中不良", 0.90),
        ("IMBALANCE", "转子不平衡", 0.84),
    ],
    "TEMPERATURE": [
        ("LUBRICATION_FAILURE", "润滑不良", 1.00),
        ("COOLING_BLOCKAGE", "冷却系统堵塞", 0.90),
        ("BEARING_WEAR", "轴承磨损导致温升", 0.84),
    ],
    "PRESSURE": [
        ("SEAL_LEAK", "密封泄漏", 1.00),
        ("DISCHARGE_BLOCKAGE", "出口管路堵塞", 0.90),
    ],
    "CURRENT": [
        ("MOTOR_OVERLOAD", "电机过载", 1.00),
        ("WINDING_FAULT", "绕组故障", 0.88),
        ("MISALIGNMENT", "联轴器对中不良导致负载上升", 0.80),
    ],
    "FLOW": [
        ("SEAL_LEAK", "密封泄漏导致流量下降", 1.00),
        ("FILTER_BLOCKAGE", "过滤器/管路堵塞", 0.90),
    ],
    "SPEED": [
        ("SPEED_DEVIATION", "转速偏离工况", 1.00),
    ],
    "GENERIC": [
        ("PROCESS_ANOMALY", "工艺参数异常", 1.00),
    ],
}


def _add_candidate(
    candidates: dict[str, dict[str, Any]],
    fault_code: str,
    name: str,
    probability: float,
    evidence: str,
    severity: str,
) -> None:
    probability = max(0.0, min(1.0, float(probability)))
    existing = candidates.get(fault_code)
    if existing is None or probability > existing["probability"]:
        candidates[fault_code] = {
            "faultCode": fault_code,
            "name": name,
            "probability": round(probability, 4),
            "evidence": [evidence],
            "severity": severity,
            "confidenceLabel": confidence_label(probability),
        }
    elif evidence not in existing["evidence"]:
        existing["evidence"].append(evidence)
        existing["probability"] = round(
            max(existing["probability"], probability), 4
        )
        existing["confidenceLabel"] = confidence_label(
            existing["probability"]
        )


def _severity(probability: float) -> str:
    if probability >= 0.90:
        return "HIGH"
    if probability >= 0.75:
        return "MEDIUM"
    return "LOW"


def _iter_observations(payload: Mapping[str, Any]) -> Iterable[Mapping[str, Any]]:
    telemetry = (
        payload.get("telemetry")
        or payload.get("sensorData")
        or payload.get("signals")
        or []
    )
    if isinstance(telemetry, list):
        for item in telemetry:
            if isinstance(item, Mapping):
                yield item


def _iter_alarms(payload: Mapping[str, Any]) -> Iterable[Mapping[str, Any]]:
    alarms = payload.get("alarms") or payload.get("alarmList") or []
    if isinstance(alarms, list):
        for item in alarms:
            if isinstance(item, Mapping):
                yield item


def _alarm_probability(level: Any) -> float:
    return {
        "WARNING": 0.62,
        "ALARM": 0.74,
        "CRITICAL": 0.86,
        "STOP": 0.92,
    }.get(str(level or "").upper(), 0.60)


def _stub_result(payload: Mapping[str, Any], mode: str = "STUB") -> dict[str, Any]:
    condition = canonical_condition(payload.get("condition"))
    if condition == "UNKNOWN":
        condition = match_condition(payload.get("speedHz"))
    equipment = (
        payload.get("equipmentName")
        or payload.get("deviceName")
        or payload.get("equipmentId")
        or "设备"
    )
    fault_candidates: dict[str, dict[str, Any]] = {}
    notes: list[str] = []
    observations = 0
    exceeded = 0

    if condition == "UNKNOWN":
        notes.append("工况未知或超出 20/30/40Hz ±5%，仅展示数据，不进行故障推理")
    else:
        for item in _iter_observations(payload):
            observations += 1
            param = item.get("paramCode") or item.get("pointCode") or item.get("name")
            name = item.get("name")
            kind = _classify(param, name)
            value = _as_float(item.get("value"))
            threshold = _as_float(
                item.get("thresholdValue")
                if item.get("thresholdValue") is not None
                else item.get("threshold")
            )
            unit = str(item.get("unit") or "")
            quality = str(item.get("quality") or "GOOD").upper()
            if (
                item.get("sensorAnomaly")
                or quality in {"BAD", "FLAT_VALUES"}
                or str(item.get("signal") or "").upper() == "FLAT_VALUES"
            ):
                _add_candidate(
                    fault_candidates,
                    "SENSOR_FAULT",
                    "传感器异常/恒值",
                    0.88,
                    f"{param or '测点'} 质量位 {quality}，疑似传感器恒值或失效",
                    "HIGH",
                )
                continue
            if value is None or threshold is None:
                continue
            direction = str(item.get("direction") or "HIGH").upper()
            is_low = direction in {"LOW", "LT", "BELOW"}
            breached = value < threshold if is_low else value > threshold
            if not breached:
                continue
            exceeded += 1
            span = max(abs(threshold) * 0.20, 1.0)
            ratio = min(abs(value - threshold) / span, 1.0)
            base = 0.68 + 0.22 * ratio
            if kind == "PRESSURE" and is_low:
                templates = [
                    ("SEAL_LEAK", "密封泄漏/吸入不足", 1.00),
                    ("FILTER_BLOCKAGE", "过滤器/入口堵塞", 0.86),
                ]
            else:
                templates = _FAULT_TEMPLATES.get(
                    kind, _FAULT_TEMPLATES["GENERIC"]
                )
            for index, (code, fault_name, weight) in enumerate(templates):
                probability = max(0.40, min(0.95, base * weight - index * 0.06))
                _add_candidate(
                    fault_candidates,
                    code,
                    fault_name,
                    probability,
                    (
                        f"{equipment} {param or name or '测点'} 当前 {value:g}{unit}，"
                        f"{'低于' if is_low else '超过'}阈值 {threshold:g}{unit}"
                    ),
                    _severity(probability),
                )

        for alarm in _iter_alarms(payload):
            param = alarm.get("paramCode")
            level = alarm.get("level")
            kind = _classify(param)
            value = _as_float(alarm.get("value"))
            threshold = _as_float(alarm.get("thresholdValue"))
            templates = (
                [
                    ("SEAL_LEAK", "密封泄漏/吸入不足", 1.00),
                    ("FILTER_BLOCKAGE", "过滤器/入口堵塞", 0.85),
                ]
                if kind == "PRESSURE"
                else _FAULT_TEMPLATES.get(kind, _FAULT_TEMPLATES["GENERIC"])
            )
            base = _alarm_probability(level)
            for index, (code, fault_name, weight) in enumerate(templates):
                probability = max(0.40, min(0.95, base * weight - index * 0.05))
                if value is not None and threshold is not None:
                    evidence = (
                        f"{equipment} 存在 {level} 告警"
                        f"（{param} {value:g}/阈值 {threshold:g}）"
                    )
                elif value is not None:
                    evidence = f"{equipment} 存在 {level} 告警（{param} {value:g}）"
                elif threshold is not None:
                    evidence = (
                        f"{equipment} 存在 {level} 告警（{param}/阈值 {threshold:g}）"
                    )
                else:
                    evidence = f"{equipment} 存在 {level} 告警"
                _add_candidate(
                    fault_candidates,
                    code,
                    fault_name,
                    probability,
                    evidence,
                    _severity(probability),
                )

    faults = sorted(
        fault_candidates.values(),
        key=lambda item: item["probability"],
        reverse=True,
    )[:3]

    if condition != "UNKNOWN":
        if not faults:
            notes.append("未发现越限或有效告警，机理桩无故障结论")
        elif observations or list(_iter_alarms(payload)):
            notes.append(
                f"规则推导依据 {observations} 个测点与告警信号生成候选，"
                "未使用训练模型"
            )
    if mode == "STUB_FALLBACK":
        notes.append("机理模型服务不可用，已降级为规则推导")

    top = faults[0]["probability"] if faults else 0.0
    return {
        "contract": "AI-02",
        "mode": mode,
        "mock": True,
        "modelVersion": STUB_VERSION,
        "condition": condition,
        "diagnosisEligible": condition != "UNKNOWN" and top >= CONFIDENCE_OBSERVED,
        "faults": faults,
        "notes": notes,
        "source": "RULE_STUB" if mode == "STUB" else "RULE_STUB_FALLBACK",
        "fallbackReason": None,
    }


def _mock_result(payload: Mapping[str, Any], scenario: str) -> dict[str, Any]:
    """Deterministic ``PDM_MECHANISM_MODE=mock`` fixture for C-01..C-03."""
    fixture = MOCK_SCENARIOS[str(scenario)]
    condition = canonical_condition(payload.get("condition"))
    if condition == "UNKNOWN":
        condition = match_condition(payload.get("speedHz"))
    if condition == "UNKNOWN":
        # The fixture is intentionally standalone (equipmentId + mockScenario)
        # so contract tests do not need to invent a speed; it never claims a
        # real mechanism conclusion.
        condition = "30HZ"
    probability = float(fixture["probability"])
    fault = {
        "faultCode": fixture["faultCode"],
        "name": fixture["name"],
        "probability": probability,
        "evidence": list(fixture["evidence"]),
        "severity": fixture["severity"],
        "confidenceLabel": confidence_label(probability),
    }
    return {
        "contract": "AI-02",
        "mode": "STUB",
        "mock": True,
        "modelVersion": STUB_VERSION,
        "condition": condition,
        "diagnosisEligible": probability >= CONFIDENCE_OBSERVED,
        "faults": [fault],
        "notes": [
            f"mock 夹具 {scenario} 仅用于 P1 契约测试，不是训练模型或真实机理结论"
        ],
        "source": "RULE_STUB",
        "fallbackReason": None,
    }


def normalize_mechanism_result(data: Mapping[str, Any]) -> dict[str, Any]:
    """Normalize an externally supplied mechanism result to AI-02 shape."""
    raw_faults = data.get("faults") or data.get("topFaults") or []
    faults: list[dict[str, Any]] = []
    if isinstance(raw_faults, list):
        for item in raw_faults:
            if not isinstance(item, Mapping):
                continue
            probability = _as_float(item.get("probability"))
            if probability is None:
                probability = _as_float(item.get("confidence")) or 0.0
            probability = max(0.0, min(1.0, probability))
            code = str(item.get("faultCode") or item.get("code") or "UNKNOWN")
            faults.append(
                {
                    "faultCode": code,
                    "name": str(item.get("name") or code),
                    "probability": round(probability, 4),
                    "evidence": [
                        str(x) for x in (item.get("evidence") or []) if str(x)
                    ],
                    "severity": str(item.get("severity") or _severity(probability)),
                    "confidenceLabel": confidence_label(probability),
                }
            )
    faults.sort(key=lambda item: item["probability"], reverse=True)
    faults = faults[:3]
    condition = canonical_condition(data.get("condition"))
    top = faults[0]["probability"] if faults else 0.0
    mode = str(data.get("mode") or "MODEL")
    mock_value = data.get("mock")
    # STUB/STUB_FALLBACK are by definition rule-stub output.  A caller must
    # not be able to downgrade that label by supplying mock=false (for
    # example through a pydantic default when the field was omitted).
    if mode in {"STUB", "STUB_FALLBACK"}:
        mock = True
    elif isinstance(mock_value, str):
        mock = mock_value.strip().lower() in {"1", "true", "yes", "on"}
    else:
        mock = bool(mock_value) if mock_value is not None else False
    return {
        "contract": "AI-02",
        "mode": mode,
        "mock": mock,
        "modelVersion": str(data.get("modelVersion") or data.get("version") or "model"),
        "condition": condition,
        "diagnosisEligible": bool(
            data.get("diagnosisEligible", condition != "UNKNOWN" and top >= CONFIDENCE_OBSERVED)
        ),
        "faults": faults,
        "notes": [str(x) for x in (data.get("notes") or []) if str(x)],
        "source": str(data.get("source") or ("RULE_STUB" if mock else "MODEL")),
        "fallbackReason": data.get("fallbackReason"),
    }


class MechanismAdapter:
    """Remote mechanism service with deterministic stub fallback."""

    def __init__(
        self,
        service_url: str = "",
        timeout_seconds: float = 10.0,
        mode: str = "",
    ) -> None:
        self.service_url = (service_url or "").strip()
        self.timeout_seconds = float(timeout_seconds or 10.0)
        normalized = str(mode or "").strip().lower()
        if not normalized:
            # Backward-compatible default for direct adapter construction: a
            # configured URL means remote.  Settings always passes an explicit
            # PDM_MECHANISM_MODE (default stub), so deployment defaults remain
            # the conservative rule stub.
            normalized = "remote" if self.service_url else "stub"
        self.mode = normalized if normalized in VALID_MODES else "stub"

    def _remote(self, payload: Mapping[str, Any]) -> Mapping[str, Any]:
        body = {
            "equipmentId": payload.get("equipmentId"),
            "equipmentName": payload.get("equipmentName"),
            "equipmentType": payload.get("equipmentType"),
            "condition": payload.get("condition"),
            "speedHz": payload.get("speedHz"),
            "telemetry": payload.get("telemetry") or [],
            "alarms": payload.get("alarms") or [],
        }
        request_id = str(payload.get("requestId") or "")
        data = json.dumps(body, ensure_ascii=False).encode("utf-8")
        request = urllib.request.Request(
            self.service_url,
            data=data,
            method="POST",
            headers={
                "Content-Type": "application/json",
                "Accept": "application/json",
                "X-Request-ID": request_id,
            },
        )
        with urllib.request.urlopen(
            request, timeout=self.timeout_seconds
        ) as response:
            status = getattr(response, "status", 200)
            if status < 200 or status >= 300:
                raise RuntimeError("mechanism service returned non-2xx")
            raw = response.read()
        parsed = json.loads(raw.decode("utf-8"))
        if not isinstance(parsed, Mapping):
            raise ValueError("mechanism response must be an object")
        return parsed

    def analyze(self, payload: Mapping[str, Any]) -> dict[str, Any]:
        scenario = str(payload.get("mockScenario") or "").strip()
        if scenario:
            if self.mode != "mock":
                # Fixtures are contract-test only.  In remote mode the caller
                # gets an explicit 400 instead of a fabricated trained result;
                # in stub mode the fixture is ignored and the ordinary rule
                # stub runs (the response remains mock=true).
                if self.mode == "remote":
                    raise MockScenarioForbidden(
                        "mockScenario is only available when PDM_MECHANISM_MODE=mock"
                    )
                stub = _stub_result(payload, mode="STUB")
                stub["notes"].append(
                    "PDM_MECHANISM_MODE 不是 mock，已忽略 mockScenario"
                )
                return stub
            if scenario not in MOCK_SCENARIOS:
                raise MockScenarioForbidden("unknown mockScenario")
            return _mock_result(payload, scenario)

        if self.mode == "mock":
            # No fixture supplied: deterministic rule stub, still mock-labelled.
            return _stub_result(payload, mode="STUB")

        if self.mode == "remote":
            if not self.service_url:
                fallback = _stub_result(payload, mode="STUB_FALLBACK")
                fallback["fallbackReason"] = "MODEL_SERVICE_UNAVAILABLE"
                fallback["notes"].append(
                    "PDM_MECHANISM_MODE=remote 但未配置机理服务，已降级为规则推导"
                )
                return fallback
            try:
                remote = self._remote(payload)
                normalized = normalize_mechanism_result(remote)
                # A remote model may omit the condition; retain the locally
                # computed one instead of silently disabling diagnosis.
                if normalized["condition"] == "UNKNOWN":
                    normalized["condition"] = _stub_result(
                        payload, mode="STUB"
                    )["condition"]
                # Preserve any remote mode (MODEL/STUB); never relabel a
                # remote stub as a trained model.  Only the fallback path
                # below is ours.
                normalized["modelVersion"] = str(
                    remote.get("modelVersion")
                    or remote.get("version")
                    or normalized.get("modelVersion")
                    or "model"
                )
                normalized["mock"] = bool(
                    remote.get(
                        "mock",
                        normalized.get("mode") in {"STUB", "STUB_FALLBACK"},
                    )
                )
                normalized["diagnosisEligible"] = bool(
                    normalized["condition"] != "UNKNOWN"
                    and normalized["faults"]
                    and normalized["faults"][0]["probability"]
                    >= CONFIDENCE_OBSERVED
                )
                return normalized
            except Exception:  # noqa: BLE001 - upstream failures degrade predictably
                fallback = _stub_result(payload, mode="STUB_FALLBACK")
                fallback["fallbackReason"] = "MODEL_SERVICE_UNAVAILABLE"
                return fallback

        # Default: deterministic rule stub, never a trained model.
        return _stub_result(payload, mode="STUB")

    @staticmethod
    def normalize(data: Mapping[str, Any]) -> dict[str, Any]:
        return normalize_mechanism_result(data)
