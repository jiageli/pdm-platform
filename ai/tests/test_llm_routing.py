"""LLM routing, retry, failover and circuit-breaker tests (mock transport)."""

from __future__ import annotations

import asyncio
import importlib.util
import json
import unittest

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("httpx", "pydantic")
)


def _settings(**overrides):
    from app.config import Settings

    base = {
        "llm_base_url": "https://qwen.invalid/v1/chat/completions",
        "llm_api_key": "secret-qwen-key",
        "llm_model": "qwen-test",
    }
    base.update(overrides)
    return Settings(**base)


def _ok(content: str):
    import httpx

    return httpx.Response(
        200,
        json={"choices": [{"message": {"content": content}}]},
    )


async def _no_sleep(_seconds: float) -> None:
    return None


@unittest.skipUnless(DEPS, "httpx/pydantic not installed")
class LLMRoutingTest(unittest.TestCase):
    def test_default_timeout_and_retries(self) -> None:
        from app.llm import LLMRouter

        router = LLMRouter(_settings(), sleep=_no_sleep)
        provider = router.providers[0]
        self.assertEqual(provider.timeout_seconds, 10.0)
        self.assertEqual(provider.max_retries, 2)
        self.assertEqual(provider.chat_url(), "https://qwen.invalid/v1/chat/completions")
        # httpx logs the complete endpoint at INFO; PDM forbids that.
        import logging

        self.assertGreaterEqual(logging.getLogger("httpx").level, logging.WARNING)

    def test_primary_success(self) -> None:
        import httpx

        from app.llm import LLMRouter

        calls = []

        def handler(request):
            calls.append(str(request.url))
            self.assertEqual(
                request.headers["Authorization"], "Bearer secret-qwen-key"
            )
            return _ok(
                json.dumps(
                    {
                        "analysis": "数据分析",
                        "suggestions": [{"text": "建议"}],
                    },
                    ensure_ascii=False,
                )
            )

        router = LLMRouter(
            _settings(), transport=httpx.MockTransport(handler), sleep=_no_sleep
        )
        result = asyncio.run(
            router.generate_json([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertTrue(result.request_sent)
        self.assertEqual(result.provider, "qwen")
        self.assertEqual(result.attempts, 1)
        self.assertEqual(result.data["analysis"], "数据分析")
        self.assertEqual(len(calls), 1)

    def test_retries_then_succeeds(self) -> None:
        import httpx

        from app.llm import LLMRouter

        calls = []

        def handler(_request):
            calls.append(1)
            if len(calls) < 3:
                return httpx.Response(503, json={"error": "busy"})
            return _ok("ok")

        router = LLMRouter(
            _settings(), transport=httpx.MockTransport(handler), sleep=_no_sleep
        )
        result = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertEqual(result.attempts, 3)
        self.assertEqual(len(calls), 3)

    def test_failover_to_deepseek(self) -> None:
        import httpx

        from app.llm import LLMRouter

        calls = {"qwen": 0, "deepseek": 0}

        def handler(request):
            if "qwen.invalid" in str(request.url):
                calls["qwen"] += 1
                return httpx.Response(500, json={"error": "down"})
            calls["deepseek"] += 1
            return _ok("backup answer")

        settings = _settings(
            llm_backup_base_url="https://deepseek.invalid/v1/chat/completions",
            llm_backup_api_key="secret-deepseek-key",
            llm_backup_model="deepseek-test",
        )
        router = LLMRouter(
            settings, transport=httpx.MockTransport(handler), sleep=_no_sleep
        )
        result = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertEqual(result.provider, "deepseek")
        self.assertEqual(calls["qwen"], 3)  # 1 + 2 retries
        self.assertEqual(calls["deepseek"], 1)
        self.assertEqual(result.attempted_providers, ["qwen", "deepseek"])

    def test_all_providers_fail_is_structured(self) -> None:
        import httpx

        from app.llm import LLMRouter

        def handler(_request):
            return httpx.Response(500, json={"error": "down"})

        router = LLMRouter(
            _settings(
                llm_max_retries=0,
                llm_backup_base_url="https://deepseek.invalid/v1/chat/completions",
                llm_backup_api_key="secret-deepseek-key",
                llm_backup_model="deepseek-test",
            ),
            transport=httpx.MockTransport(handler),
            sleep=_no_sleep,
        )
        result = asyncio.run(router.chat([{"role": "user", "content": "hello"}]))
        self.assertFalse(result.ok)
        self.assertEqual(result.error_code, "HTTP_500")
        self.assertNotIn("secret", result.error_message)
        self.assertEqual(result.attempted_providers, ["qwen", "deepseek"])

    def test_circuit_opens_and_half_open_recovers(self) -> None:
        import httpx

        from app.llm import LLMRouter

        now = [1000.0]
        calls = []
        healthy = [False]

        def handler(_request):
            calls.append(1)
            if healthy[0]:
                return _ok("recovered")
            return httpx.Response(500, json={"error": "down"})

        router = LLMRouter(
            _settings(llm_max_retries=0),
            transport=httpx.MockTransport(handler),
            clock=lambda: now[0],
            sleep=_no_sleep,
        )
        for _ in range(3):
            result = asyncio.run(
                router.chat([{"role": "user", "content": "hello"}])
            )
            self.assertFalse(result.ok)
        self.assertEqual(router.breakers["qwen"].state(), "OPEN")
        before = len(calls)
        blocked = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        self.assertFalse(blocked.ok)
        self.assertEqual(blocked.error_code, "CIRCUIT_OPEN")
        self.assertFalse(blocked.request_sent)
        self.assertEqual(len(calls), before)

        now[0] += 61
        self.assertEqual(router.breakers["qwen"].state(), "HALF_OPEN")
        healthy[0] = True
        recovered = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(recovered.ok)
        self.assertEqual(router.breakers["qwen"].state(), "CLOSED")

    def test_not_configured(self) -> None:
        from app.config import Settings
        from app.llm import LLMRouter

        router = LLMRouter(Settings.from_env({}), sleep=_no_sleep)
        result = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        self.assertFalse(result.ok)
        self.assertEqual(result.error_code, "NOT_CONFIGURED")

    def test_parse_json_fences(self) -> None:
        from app.llm import parse_json_text

        self.assertEqual(
            parse_json_text('```json\n{"a": 1}\n```'),
            {"a": 1},
        )
        self.assertEqual(
            parse_json_text('prefix {"a": 2} suffix'),
            {"a": 2},
        )
        self.assertIsNone(parse_json_text("not json"))

    def test_thinking_disabled_by_default(self) -> None:
        import httpx

        from app.llm import LLMRouter

        payloads = []

        def handler(request):
            payloads.append(json.loads(request.content))
            return _ok('{"answer": "ok"}')

        router = LLMRouter(
            _settings(), transport=httpx.MockTransport(handler), sleep=_no_sleep
        )
        result = asyncio.run(
            router.generate_json([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertEqual(
            payloads[0]["chat_template_kwargs"], {"enable_thinking": False}
        )
        self.assertTrue(
            router.snapshot()["providers"][0]["thinkingDisabled"]
        )

    def test_thinking_can_be_reenabled(self) -> None:
        import httpx

        from app.llm import LLMRouter

        payloads = []

        def handler(request):
            payloads.append(json.loads(request.content))
            return _ok('{"answer": "ok"}')

        router = LLMRouter(
            _settings(llm_disable_thinking=False),
            transport=httpx.MockTransport(handler),
            sleep=_no_sleep,
        )
        result = asyncio.run(
            router.generate_json([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertNotIn("chat_template_kwargs", payloads[0])
        self.assertFalse(
            router.snapshot()["providers"][0]["thinkingDisabled"]
        )

    def test_provider_rejects_thinking_extension_retries_plain(self) -> None:
        import httpx

        from app.llm import LLMRouter

        payloads = []

        def handler(request):
            body = json.loads(request.content)
            payloads.append(body)
            if "chat_template_kwargs" in body:
                return httpx.Response(
                    400, json={"error": "unknown field chat_template_kwargs"}
                )
            return _ok('{"answer": "ok"}')

        router = LLMRouter(
            _settings(), transport=httpx.MockTransport(handler), sleep=_no_sleep
        )
        result = asyncio.run(
            router.generate_json([{"role": "user", "content": "hello"}])
        )
        self.assertTrue(result.ok)
        self.assertTrue(result.request_sent)
        self.assertEqual(len(payloads), 2)
        self.assertNotIn("chat_template_kwargs", payloads[1])

    def test_provider_names_follow_configured_models(self) -> None:
        """P1 injects DeepSeek primary + Qwen fallback (slot order reversed)."""
        from app.llm import LLMRouter

        router = LLMRouter(
            _settings(
                llm_model="DeepSeek-V4.1-Flash-1017",
                llm_base_url="https://primary.invalid/v1/chat/completions",
                llm_backup_base_url="https://backup.invalid/v1/chat/completions",
                llm_backup_api_key="secret-backup-key",
                llm_backup_model="Qwen/Qwen3.8-27B",
            ),
            sleep=_no_sleep,
        )
        self.assertEqual([p.name for p in router.providers], ["deepseek", "qwen"])
        self.assertEqual(set(router.breakers), {"deepseek", "qwen"})
        rendered = json.dumps(router.snapshot())
        self.assertNotIn("primary.invalid", rendered)
        self.assertNotIn("secret-backup-key", rendered)

    def test_secret_not_in_repr_or_snapshot(self) -> None:
        from app.llm import LLMRouter

        router = LLMRouter(_settings(), sleep=_no_sleep)
        rendered = repr(router.providers[0]) + json.dumps(router.snapshot())
        self.assertNotIn("secret-qwen-key", rendered)
        self.assertNotIn("qwen.invalid", rendered)


if __name__ == "__main__":
    unittest.main()
