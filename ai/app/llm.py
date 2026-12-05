"""LLM integration: Qwen primary, DeepSeek backup, retry and circuit breaker.

Only integration code lives here; no training or fine-tuning.  Configuration
comes exclusively from environment variables (see ``config.Settings``).  A
provider is used only when its base URL, API key and model are all present.

Failure policy:
  * per-call timeout 10 s (configurable);
  * 2 retries (3 attempts total) for timeout/429/5xx/network errors;
  * circuit opens after 3 consecutive provider failures for 60 s;
  * if both providers fail, the caller receives a structured failure and the
    service degrades to deterministic rule advice marked ``AI 生成失败``.

Secrets never appear in returned error messages, logs or repr output.
"""

from __future__ import annotations

import asyncio
import json
import logging
import time
from dataclasses import dataclass, field
from typing import Any, Awaitable, Callable, Mapping, Sequence

import httpx

from .config import Settings

RETRYABLE_STATUS = {408, 425, 429, 500, 502, 503, 504}


def provider_label(slot_name: str, model: str) -> str:
    """Human/audit provider label derived from the configured model.

    The deployment's generic slots are ``PDM_LLM_*`` (primary) and
    ``PDM_LLM_FALLBACK_*`` (backup); the actual vendors can differ between
    environments.  Deriving the label from the model name keeps audit
    metadata truthful without exposing the model identifier itself.
    """
    lowered = str(model or "").lower()
    if "qwen" in lowered:
        return "qwen"
    if "deepseek" in lowered:
        return "deepseek"
    return str(slot_name or "provider")


@dataclass(frozen=True)
class ProviderConfig:
    name: str
    base_url: str = field(default="", repr=False)
    api_key: str = field(default="", repr=False)
    model: str = field(default="", repr=False)
    timeout_seconds: float = 10.0
    max_retries: int = 2
    disable_thinking: bool = True

    @property
    def configured(self) -> bool:
        return bool(self.base_url and self.api_key and self.model)

    def chat_url(self) -> str:
        """Return the configured endpoint verbatim.

        P1 injects ``PDM_LLM_BASE_URL`` as a *complete* chat/completions URL
        (already including ``/v1/chat/completions``).  Appending a path here
        would silently send traffic to the wrong resource, so the value is
        used as-is.  The endpoint is never logged or returned to callers.
        """
        return self.base_url.strip()


@dataclass
class LLMResult:
    ok: bool
    text: str = ""
    data: dict[str, Any] | None = None
    provider: str = ""
    model: str = ""
    attempts: int = 0
    error_code: str = ""
    error_message: str = ""
    latency_ms: int = 0
    attempted_providers: list[str] = field(default_factory=list)
    # True only when at least one HTTP request was actually sent.  A circuit
    # that is OPEN before the call must not be reported as ``llmCalled=true``.
    request_sent: bool = False


class CircuitBreaker:
    """Consecutive-failure circuit breaker with half-open probe."""

    def __init__(
        self,
        failures: int = 3,
        cooldown_seconds: float = 60.0,
        clock: Callable[[], float] | None = None,
    ) -> None:
        self.threshold = max(1, int(failures))
        self.cooldown_seconds = max(0.1, float(cooldown_seconds))
        self._clock = clock or time.monotonic
        self.failures = 0
        self.opened_at: float | None = None

    def state(self) -> str:
        if self.opened_at is None or self.failures < self.threshold:
            return "CLOSED"
        if self._clock() - self.opened_at >= self.cooldown_seconds:
            return "HALF_OPEN"
        return "OPEN"

    def allow(self) -> bool:
        return self.state() != "OPEN"

    def record_success(self) -> None:
        self.failures = 0
        self.opened_at = None

    def record_failure(self) -> None:
        if self.state() == "HALF_OPEN":
            self.failures = self.threshold
            self.opened_at = self._clock()
            return
        self.failures += 1
        if self.failures >= self.threshold:
            self.opened_at = self._clock()

    def snapshot(self) -> dict[str, Any]:
        state = self.state()
        return {
            "state": state,
            "failures": self.failures,
            "openedAt": self.opened_at,
            "cooldownSeconds": self.cooldown_seconds,
        }


def _content_from_payload(payload: Mapping[str, Any]) -> str:
    choices = payload.get("choices")
    if isinstance(choices, list) and choices:
        first = choices[0] if isinstance(choices[0], Mapping) else {}
        message = first.get("message") if isinstance(first, Mapping) else None
        if isinstance(message, Mapping):
            content = message.get("content")
            if isinstance(content, str):
                return content
            if isinstance(content, list):
                parts = [
                    str(part.get("text") or "")
                    for part in content
                    if isinstance(part, Mapping)
                ]
                return "".join(parts)
        text = first.get("text") if isinstance(first, Mapping) else None
        if isinstance(text, str):
            return text
    output = payload.get("output")
    if isinstance(output, Mapping) and isinstance(output.get("text"), str):
        return output["text"]
    if isinstance(payload.get("response"), str):
        return payload["response"]
    return ""


def parse_json_text(text: str) -> dict[str, Any] | None:
    """Parse JSON, tolerating markdown fences and leading prose."""
    value = str(text or "").strip()
    if not value:
        return None
    if value.startswith("```"):
        lines = value.splitlines()
        if lines and lines[0].startswith("```"):
            lines = lines[1:]
        if lines and lines[-1].strip().startswith("```"):
            lines = lines[:-1]
        value = "\n".join(lines).strip()
    try:
        parsed = json.loads(value)
        return parsed if isinstance(parsed, dict) else None
    except (json.JSONDecodeError, TypeError, ValueError):
        pass
    start = value.find("{")
    end = value.rfind("}")
    if start < 0 or end <= start:
        return None
    try:
        parsed = json.loads(value[start : end + 1])
        return parsed if isinstance(parsed, dict) else None
    except (json.JSONDecodeError, TypeError, ValueError):
        return None


class LLMRouter:
    """Ordered provider router with failover, retry and circuit breaking."""

    def __init__(
        self,
        settings: Settings,
        transport: httpx.AsyncBaseTransport | None = None,
        clock: Callable[[], float] | None = None,
        sleep: Callable[[float], Awaitable[None]] | None = None,
    ) -> None:
        # httpx's INFO access log prints the full endpoint URL.  PDM policy
        # forbids writing base URLs (or credentials) to logs, so silence the
        # transport loggers here as well as in app.main.create_app.
        logging.getLogger("httpx").setLevel(logging.WARNING)
        logging.getLogger("httpcore").setLevel(logging.WARNING)
        self.settings = settings
        self._transport = transport
        self._clock = clock or time.monotonic
        self._sleep = sleep or asyncio.sleep
        # Provider labels describe the *configured model*, not a hard-coded
        # vendor slot.  P1 injects DeepSeek as the primary model and Qwen as
        # the fallback, which is the reverse of the original P0-A slot order;
        # deriving the label from the model keeps /v1/routing, circuit keys and
        # audit metadata truthful without exposing the endpoint or key.
        primary_name = provider_label("qwen", settings.llm_model)
        self.providers = [
            ProviderConfig(
                name=primary_name,
                base_url=settings.llm_base_url,
                api_key=settings.llm_api_key,
                model=settings.llm_model,
                timeout_seconds=settings.llm_timeout_seconds,
                max_retries=settings.llm_max_retries,
                disable_thinking=settings.llm_disable_thinking,
            )
        ]
        if settings.backup_configured:
            backup_name = provider_label("deepseek", settings.llm_backup_model)
            if backup_name == primary_name:
                backup_name = f"{backup_name}-backup"
            self.providers.append(
                ProviderConfig(
                    name=backup_name,
                    base_url=settings.llm_backup_base_url,
                    api_key=settings.llm_backup_api_key,
                    model=settings.llm_backup_model,
                    timeout_seconds=settings.llm_timeout_seconds,
                    max_retries=settings.llm_max_retries,
                    disable_thinking=settings.llm_disable_thinking,
                )
            )
        self.breakers = {
            provider.name: CircuitBreaker(
                failures=settings.llm_circuit_failures,
                cooldown_seconds=settings.llm_circuit_cooldown_seconds,
                clock=self._clock,
            )
            for provider in self.providers
        }

    @property
    def configured_providers(self) -> list[ProviderConfig]:
        return [provider for provider in self.providers if provider.configured]

    def snapshot(self) -> dict[str, Any]:
        """Non-secret routing status for diagnostics endpoints."""
        return {
            "providers": [
                {
                    "name": provider.name,
                    "configured": provider.configured,
                    "timeoutSeconds": provider.timeout_seconds,
                    "maxRetries": provider.max_retries,
                    "thinkingDisabled": provider.disable_thinking,
                    "circuit": self.breakers[provider.name].snapshot(),
                }
                for provider in self.providers
            ]
        }

    async def _call_once(
        self,
        provider: ProviderConfig,
        messages: Sequence[Mapping[str, str]],
        temperature: float,
        max_tokens: int,
        json_mode: bool,
        timeout_seconds: float | None = None,
    ) -> tuple[bool, str, str, int]:
        payload: dict[str, Any] = {
            "model": provider.model,
            "messages": list(messages),
            "temperature": float(temperature),
            "max_tokens": int(max_tokens),
        }
        if json_mode:
            payload["response_format"] = {"type": "json_object"}
        if provider.disable_thinking:
            # vLLM/Qwen-compatible switch.  The P1 injected models otherwise
            # spend the whole 10 s budget on hidden reasoning tokens before
            # emitting the small JSON contract.
            payload["chat_template_kwargs"] = {"enable_thinking": False}
        timeout = (
            provider.timeout_seconds
            if timeout_seconds is None
            else max(0.05, float(timeout_seconds))
        )
        started = self._clock()
        headers = {
            "Authorization": f"Bearer {provider.api_key}",
            "Content-Type": "application/json",
            "Accept": "application/json",
        }
        try:
            async with httpx.AsyncClient(
                timeout=timeout,
                transport=self._transport,
            ) as client:
                response = await client.post(
                    provider.chat_url(),
                    headers=headers,
                    json=payload,
                )
                # Some OpenAI-compatible providers reject the vLLM extension
                # with 400.  Retry once with the plain contract body so a
                # provider switch never turns a benign extra field into an
                # outage.  A 400 is immediate, so this stays inside the same
                # per-call timeout budget.
                if (
                    response.status_code == 400
                    and provider.disable_thinking
                ):
                    plain = {
                        key: value
                        for key, value in payload.items()
                        if key != "chat_template_kwargs"
                    }
                    started = self._clock()
                    response = await client.post(
                        provider.chat_url(),
                        headers=headers,
                        json=plain,
                    )
            latency = int((self._clock() - started) * 1000)
            if response.status_code < 200 or response.status_code >= 300:
                code = f"HTTP_{response.status_code}"
                return False, "", code, latency
            parsed = response.json()
            text = _content_from_payload(parsed)
            if not text.strip():
                return False, "", "EMPTY_RESPONSE", latency
            return True, text, "", latency
        except httpx.TimeoutException:
            return (
                False,
                "",
                "TIMEOUT",
                int((self._clock() - started) * 1000),
            )
        except httpx.RequestError:
            return (
                False,
                "",
                "NETWORK_ERROR",
                int((self._clock() - started) * 1000),
            )
        except (ValueError, TypeError):
            return (
                False,
                "",
                "INVALID_RESPONSE",
                int((self._clock() - started) * 1000),
            )
        except Exception:  # noqa: BLE001 - never surface provider internals
            return (
                False,
                "",
                "PROVIDER_ERROR",
                int((self._clock() - started) * 1000),
            )

    async def chat(
        self,
        messages: Sequence[Mapping[str, str]],
        temperature: float = 0.2,
        max_tokens: int = 900,
        json_mode: bool = False,
    ) -> LLMResult:
        configured = self.configured_providers
        if not configured:
            return LLMResult(
                ok=False,
                error_code="NOT_CONFIGURED",
                error_message="LLM is not configured",
            )

        budget = max(0.1, float(self.settings.llm_total_budget_seconds))
        deadline = self._clock() + budget
        attempted_providers: list[str] = []
        last_code = ""
        timed_out = False
        request_sent = False
        for provider in configured:
            breaker = self.breakers[provider.name]
            if not breaker.allow():
                attempted_providers.append(provider.name)
                last_code = "CIRCUIT_OPEN"
                continue
            if self._clock() >= deadline:
                last_code = "TIMEOUT"
                timed_out = True
                break
            attempted_providers.append(provider.name)
            total_attempts = 1 + max(0, int(provider.max_retries))
            final_code = ""
            for attempt in range(total_attempts):
                remaining = deadline - self._clock()
                if remaining <= 0:
                    final_code = "TIMEOUT"
                    timed_out = True
                    break
                per_call_timeout = min(provider.timeout_seconds, remaining)
                request_sent = True
                try:
                    ok, text, error_code, latency = await asyncio.wait_for(
                        self._call_once(
                            provider,
                            messages,
                            temperature,
                            max_tokens,
                            json_mode,
                            timeout_seconds=per_call_timeout,
                        ),
                        timeout=per_call_timeout,
                    )
                except asyncio.TimeoutError:
                    ok, text, error_code, latency = (
                        False,
                        "",
                        "TIMEOUT",
                        int(per_call_timeout * 1000),
                    )
                if ok:
                    breaker.record_success()
                    return LLMResult(
                        ok=True,
                        text=text,
                        provider=provider_label(provider.name, provider.model),
                        model=provider.model,
                        attempts=attempt + 1,
                        latency_ms=latency,
                        attempted_providers=attempted_providers,
                        request_sent=True,
                    )
                final_code = error_code
                if error_code == "TIMEOUT":
                    # Design §7.2: a 10 s timeout is already at the latency
                    # budget, so retrying the same provider would exceed the
                    # 12 s synchronous cap.  Fail over instead.
                    timed_out = True
                    break
                retryable = error_code in {
                    "NETWORK_ERROR",
                    "EMPTY_RESPONSE",
                    "INVALID_RESPONSE",
                    "PROVIDER_ERROR",
                } or (
                    error_code.startswith("HTTP_")
                    and int(error_code.split("_", 1)[1]) in RETRYABLE_STATUS
                )
                if not retryable or attempt == total_attempts - 1:
                    break
                if self._clock() + min(0.05 * (2**attempt), 0.2) >= deadline:
                    final_code = "TIMEOUT"
                    timed_out = True
                    break
                await self._sleep(min(0.05 * (2**attempt), 0.2))
            breaker.record_failure()
            last_code = final_code or "PROVIDER_ERROR"

        if timed_out:
            last_code = "TIMEOUT"
        return LLMResult(
            ok=False,
            error_code=last_code or "AI_GENERATION_FAILED",
            error_message="LLM providers exhausted",
            attempted_providers=attempted_providers,
            request_sent=request_sent,
        )

    async def generate_json(
        self,
        messages: Sequence[Mapping[str, str]],
        temperature: float = 0.2,
        max_tokens: int = 900,
    ) -> LLMResult:
        result = await self.chat(
            messages,
            temperature=temperature,
            max_tokens=max_tokens,
            json_mode=True,
        )
        if not result.ok:
            return result
        parsed = parse_json_text(result.text)
        if parsed is None:
            return LLMResult(
                ok=False,
                provider=result.provider,
                model=result.model,
                attempts=result.attempts,
                error_code="INVALID_JSON",
                error_message="model output is not valid JSON",
                latency_ms=result.latency_ms,
                attempted_providers=result.attempted_providers,
                request_sent=result.request_sent,
            )
        return LLMResult(
            ok=True,
            text=result.text,
            data=parsed,
            provider=result.provider,
            model=result.model,
            attempts=result.attempts,
            latency_ms=result.latency_ms,
            attempted_providers=result.attempted_providers,
            request_sent=result.request_sent,
        )

    # Alias useful for callers that prefer explicit naming.
    async def diagnose(self, messages: Sequence[Mapping[str, str]]) -> LLMResult:
        return await self.generate_json(messages)

    async def aclose(self) -> None:
        """Kept for lifespan symmetry; clients are per-request."""
        return None
