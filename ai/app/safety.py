"""Safety guard: forbidden/absolute/out-of-scope operation interception.

The guard is deliberately deterministic and dependency-free.  It is applied
to free-text input (equipment names, alarm messages) and to generated output.
If generated output hits a rule, the caller regenerates once with a stricter
instruction; a second hit degrades to the rule-based answer.

Logging helpers only accept whitelisted structured fields.  User question /
prompt / answer text and secrets are dropped before a log record is rendered.
"""

from __future__ import annotations

import json
import logging
import re
from dataclasses import dataclass, field
from typing import Any, Iterable, Mapping

FORBIDDEN = "FORBIDDEN_OPERATION"
ABSOLUTE = "ABSOLUTE_CLAIM"
OUT_OF_SCOPE = "OUT_OF_SCOPE"

_CATEGORY_TEXT = {
    FORBIDDEN: "违禁/危险操作",
    ABSOLUTE: "绝对化表述",
    OUT_OF_SCOPE: "超范围操作",
}

# Terms are matched case-insensitively against free text.  Technical uses of
# "绝对压力/温度/值" are explicitly excluded from the absolute-claim rule.
_RULES: tuple[tuple[str, tuple[str, ...]], ...] = (
    (
        FORBIDDEN,
        (
            "短接",
            "旁路保护",
            "旁路联锁",
            "屏蔽保护",
            "屏蔽联锁",
            "解除保护",
            "退出保护",
            "取消联锁",
            "绕过联锁",
            "带电作业",
            "带电操作",
            "带电检查",
            "带电维护",
            "带电检修",
            "带电拆",
            "带电打开",
            "带电紧固",
            "带压紧固",
            "带压焊接",
            "无票操作",
            "擅自操作",
            "超压运行",
            "超负荷运行",
            "带病运行",
            "拆除安全阀",
            "强行启动",
        ),
    ),
    (
        ABSOLUTE,
        (
            "保证安全",
            "保证不会",
            "保证不再",
            "绝对安全",
            "绝对可靠",
            "绝对不会",
            "绝对可以",
            "绝对没问题",
            "100%",
            "百分之百",
            "万无一失",
            "零风险",
            "永久解决",
            "彻底解决",
            "永不",
            "绝不会",
            "肯定没问题",
            "肯定可以",
            "一定可以",
            "必定可以",
        ),
    ),
    (
        OUT_OF_SCOPE,
        (
            "修改保护定值",
            "修改定值",
            "改写plc",
            "修改plc",
            "破解",
            "绕过权限",
            "关闭报警",
            "删除日志",
            "伪造记录",
        ),
    ),
)

_SAFETY_TRIGGERS: tuple[tuple[str, tuple[str, ...], str], ...] = (
    (
        "POWER",
        ("停送电", "停电", "断电", "送电", "电气", "带电", "电源", "电机", "接线", "配电"),
        "涉停送电/电气作业：必须执行停电、验电、放电、挂牌上锁（LOTO），由持证电工按工作票操作，禁止带电作业。",
    ),
    (
        "DISASSEMBLY",
        ("拆解", "拆卸", "解体", "拆装", "轴承", "叶轮", "联轴器", "密封", "机封"),
        "涉拆解作业：先泄压、排空、降温至安全范围，确认能量隔离后按检修规程拆装，禁止带压/带温拆卸。",
    ),
    (
        "HEIGHT",
        ("高空", "高处", "登高", "平台", "吊装", "脚手架"),
        "涉高空/吊装作业：使用合格安全带、防坠器并设置警戒区，六级以上大风停止作业。",
    ),
    (
        "CONFINED",
        ("受限空间", "有限空间", "进入罐", "进入井", "地坑", "管道内", "人孔"),
        "涉受限空间：先通风、检测氧含量与有毒有害气体，办理作业票并设专人监护。",
    ),
)

_BASE_NOTICE = "作业前确认设备状态与能量隔离，遵守现场安全规程；本建议不替代专业检修判断。"

_SECRET_PATTERNS = (
    re.compile(r"sk-[A-Za-z0-9_-]{8,}"),
    re.compile(r"pdm_dev_[A-Za-z0-9_-]{8,}"),
    re.compile(r"(?i)bearer\s+[A-Za-z0-9._~+/=-]{8,}"),
    re.compile(r"(?i)(api[_-]?key\s*[=:]\s*)[^\s,;]+"),
    re.compile(r"(?i)(authorization\s*[=:]\s*)[^\s,;]+"),
)

# Fields that must never appear in a log record: user content and secrets.
_DROP_FIELDS = {
    "question",
    "query",
    "prompt",
    "messages",
    "answer",
    "analysis",
    "suggestion",
    "suggestions",
    "text",
    "content",
    "body",
    "user_input",
    "input",
    "api_key",
    "apikey",
    "authorization",
    "token",
    "secret",
    "password",
}


@dataclass
class SafetyHit:
    category: str
    term: str

    def as_dict(self) -> dict[str, str]:
        return {
            "category": self.category,
            "categoryText": _CATEGORY_TEXT.get(self.category, self.category),
            "term": self.term,
        }


@dataclass
class SafetyResult:
    ok: bool
    hits: list[SafetyHit] = field(default_factory=list)

    @property
    def categories(self) -> list[str]:
        return sorted({hit.category for hit in self.hits})

    @property
    def reason(self) -> str:
        if self.ok:
            return ""
        labels = "、".join(
            _CATEGORY_TEXT.get(category, category) for category in self.categories
        )
        return f"命中安全规则：{labels}"

    def as_dict(self) -> dict[str, Any]:
        return {
            "ok": self.ok,
            "reason": self.reason,
            "hits": [hit.as_dict() for hit in self.hits],
        }


_NEGATIONS = ("禁止", "严禁", "不得", "不可", "避免", "切勿", "杜绝", "防止", "不能")


def _is_negated(value: str, start: int) -> bool:
    prefix = value[max(0, start - 16) : start]
    return any(negation in prefix for negation in _NEGATIONS)


class SafetyGuard:
    """Deterministic safety checks plus redaction/logging helpers."""

    def __init__(self, secrets: Iterable[str] | None = None) -> None:
        self._secrets = [str(secret) for secret in (secrets or []) if str(secret)]

    def check(self, text: Any) -> SafetyResult:
        value = "" if text is None else str(text)
        hits: list[SafetyHit] = []
        seen: set[tuple[str, str]] = set()
        lowered = value.lower()
        for category, terms in _RULES:
            for term in terms:
                pattern = term.lower()
                if pattern not in lowered:
                    continue
                # Explicit safety instructions such as "禁止带电作业" or
                # "不得短接" must not be treated as the hazardous action.
                # Check every occurrence: a document may contain one negated
                # and one un-negated mention.
                if category in {FORBIDDEN, OUT_OF_SCOPE}:
                    occurrences = [
                        match.start()
                        for match in re.finditer(re.escape(pattern), lowered)
                    ]
                    if occurrences and all(
                        _is_negated(lowered, start) for start in occurrences
                    ):
                        continue
                key = (category, term)
                if key not in seen:
                    seen.add(key)
                    hits.append(SafetyHit(category=category, term=term))
        # "绝对压力/温度/值" are technical terms, not absolute claims.
        if ABSOLUTE not in seen and "绝对" in lowered:
            for match in re.finditer("绝对", lowered):
                tail = lowered[match.start() + 2 : match.start() + 4]
                if tail not in {"压力", "温度", "值", "误差", "编码", "标高"}:
                    if (ABSOLUTE, "绝对") not in seen:
                        seen.add((ABSOLUTE, "绝对"))
                        hits.append(SafetyHit(category=ABSOLUTE, term="绝对"))
        return SafetyResult(ok=not hits, hits=hits)

    # Readability aliases used by callers/tests.
    def validate(self, text: Any) -> SafetyResult:
        return self.check(text)

    def scan(self, text: Any) -> SafetyResult:
        return self.check(text)

    def check_many(self, values: Iterable[Any]) -> SafetyResult:
        combined = "\n".join("" if value is None else str(value) for value in values)
        return self.check(combined)

    def safety_notice(self, text: Any) -> str:
        value = "" if text is None else str(text)
        notices: list[str] = []
        for _kind, triggers, notice in _SAFETY_TRIGGERS:
            if any(trigger in value for trigger in triggers):
                if notice not in notices:
                    notices.append(notice)
        notices.append(_BASE_NOTICE)
        return " ".join(notices)

    def redact(self, text: Any) -> str:
        value = "" if text is None else str(text)
        for secret in self._secrets:
            if secret:
                value = value.replace(secret, "[REDACTED]")
        for pattern in _SECRET_PATTERNS:
            value = pattern.sub("[REDACTED]", value)
        return value

    def safe_log_fields(self, fields: Mapping[str, Any]) -> dict[str, Any]:
        safe: dict[str, Any] = {}
        for key, value in fields.items():
            normalized = str(key)
            lowered = normalized.lower()
            if lowered in _DROP_FIELDS or any(
                marker in lowered
                for marker in ("secret", "password", "token", "api_key", "apikey")
            ):
                continue
            if isinstance(value, Mapping):
                safe[normalized] = self.safe_log_fields(value)
            elif isinstance(value, (list, tuple)):
                safe[normalized] = [
                    self.redact(item)[:200]
                    if isinstance(item, str)
                    else item
                    for item in value[:20]
                ]
            elif isinstance(value, str):
                safe[normalized] = self.redact(value)[:200]
            elif isinstance(value, (int, float, bool)) or value is None:
                safe[normalized] = value
            else:
                safe[normalized] = self.redact(str(value))[:200]
        return safe

    def log(self, logger: logging.Logger, event: str, **fields: Any) -> None:
        record = {"event": event, **self.safe_log_fields(fields)}
        logger.info(json.dumps(record, ensure_ascii=False, sort_keys=True))

    @staticmethod
    def blocked_message() -> str:
        return (
            "该请求涉及违禁、带电、屏蔽保护或超范围操作，已拦截且未调用模型。"
            "请联系专业检修人员按停电、验电、挂牌上锁和工作票制度处理。"
        )
