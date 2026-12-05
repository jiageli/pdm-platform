"""P1 AI-02/AI-03 contract hardening tests.

These tests exercise the P1 review items that are owned by the AI service:
truthful status values, mock fixtures, citation whitelist, 12 s LLM budget,
mock/real separation and metadata-only logging.  They run fully offline with
``httpx.MockTransport``; no real model call is made.
"""

from __future__ import annotations

import asyncio
import importlib.util
import json
import time
import unittest

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("fastapi", "httpx", "pydantic")
)


async def _no_sleep(_seconds: float) -> None:
    return None


def _qa_client(**overrides):
    from app.config import Settings
    from app.main import create_app
    from fastapi.testclient import TestClient

    values = {
        "enable_v1": True,
        "api_token": "test-token",
    }
    values.update(overrides)
    app = create_app(Settings(**values))
    client = TestClient(app, headers={"Authorization": "Bearer test-token"})
    client.__enter__()
    return app, client


def _install_llm(app, handler, **settings_overrides):
    import httpx
    from app.llm import LLMRouter

    settings = app.state.settings
    # Preserve configured endpoints but keep a deterministic mock transport.
    router_settings = settings
    if settings_overrides:
        from app.config import Settings

        values = {
            "llm_base_url": settings.llm_base_url,
            "llm_api_key": settings.llm_api_key,
            "llm_model": settings.llm_model,
            "llm_backup_base_url": settings.llm_backup_base_url,
            "llm_backup_api_key": settings.llm_backup_api_key,
            "llm_backup_model": settings.llm_backup_model,
            "llm_timeout_seconds": settings.llm_timeout_seconds,
            "llm_max_retries": settings.llm_max_retries,
            "llm_total_budget_seconds": settings.llm_total_budget_seconds,
            "enable_v1": True,
            "api_token": "test-token",
        }
        values.update(settings_overrides)
        router_settings = Settings(**values)
    app.state.ai_service.llm = LLMRouter(
        router_settings,
        transport=httpx.MockTransport(handler),
        sleep=_no_sleep,
    )


def _content(httpx, payload):
    return httpx.Response(
        200,
        json={
            "choices": [
                {"message": {"content": json.dumps(payload, ensure_ascii=False)}}
            ]
        },
    )


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class MechanismModeTest(unittest.TestCase):
    def test_mock_fixtures_are_labelled_mock(self) -> None:
        from app.mechanism import MechanismAdapter

        adapter = MechanismAdapter(mode="mock")
        expected = {
            "GEAR_TOOTH_082": (0.82, "CONFIRMED"),
            "GEAR_TOOTH_065": (0.65, "SUSPECTED"),
            "GEAR_TOOTH_055": (0.55, "RECORDED"),
        }
        for scenario, (probability, label) in expected.items():
            result = adapter.analyze(
                {"equipmentId": "1001", "mockScenario": scenario}
            )
            self.assertEqual(result["mode"], "STUB")
            self.assertTrue(result["mock"])
            self.assertEqual(result["modelVersion"], "rules-stub-v1")
            self.assertEqual(result["faults"][0]["faultCode"], "GEAR_TOOTH_BREAKAGE")
            self.assertEqual(result["faults"][0]["probability"], probability)
            self.assertEqual(result["faults"][0]["confidenceLabel"], label)
            self.assertEqual(
                result["diagnosisEligible"], probability >= 0.60
            )

    def test_mock_scenario_rejected_in_remote_mode(self) -> None:
        from app.mechanism import (
            MechanismAdapter,
            MockScenarioForbidden,
        )

        adapter = MechanismAdapter(
            "http://127.0.0.1:1/mechanism", mode="remote"
        )
        with self.assertRaises(MockScenarioForbidden):
            adapter.analyze({"mockScenario": "GEAR_TOOTH_082"})

    def test_mock_scenario_ignored_in_stub_mode(self) -> None:
        from app.mechanism import MechanismAdapter

        result = MechanismAdapter(mode="stub").analyze(
            {"equipmentId": "1", "mockScenario": "GEAR_TOOTH_082"}
        )
        self.assertEqual(result["mode"], "STUB")
        self.assertTrue(result["mock"])
        self.assertEqual(result["faults"], [])
        self.assertTrue(any("忽略 mockScenario" in note for note in result["notes"]))

    def test_remote_model_keeps_mock_false(self) -> None:
        from app.mechanism import normalize_mechanism_result

        result = normalize_mechanism_result(
            {
                "mode": "MODEL",
                "modelVersion": "mech-v9",
                "condition": "30HZ",
                "faults": [
                    {"faultCode": "BEARING_WEAR", "probability": 0.8}
                ],
            }
        )
        self.assertFalse(result["mock"])
        self.assertEqual(result["source"], "MODEL")


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class StatusTruthfulnessTest(unittest.TestCase):
    def test_no_mechanism_reports_no_mechanism_without_llm(self) -> None:
        app, client = _qa_client()
        try:
            response = client.post(
                "/v1/diagnose",
                json={"equipmentId": "1", "condition": "30HZ"},
            )
            body = response.json()
            self.assertEqual(response.status_code, 200)
            self.assertEqual(body["status"], "NO_MECHANISM")
            self.assertFalse(body["degraded"])
            self.assertFalse(body["retryable"])
            self.assertFalse(body["llmCalled"])
            self.assertEqual(body["source"], "RULES")
        finally:
            client.__exit__(None, None, None)

    def test_mock_082_model_success_is_ok(self) -> None:
        app, client = _qa_client(
            mechanism_mode="mock",
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
        )
        import httpx

        _install_llm(
            app,
            lambda _request: _content(
                httpx,
                {
                    "analysis": "工况 30HZ，齿轮断齿置信度 0.82，建议复测振动趋势。",
                    "suggestions": [
                        {
                            "action": "复测齿轮箱振动",
                            "object": "1#设备齿轮箱",
                            "frequency": "每 8 小时 1 次",
                            "deadline": "48 小时内",
                            "text": "复测齿轮箱振动，对象：1#设备齿轮箱；频次：每 8 小时 1 次；时限：48 小时内。",
                        }
                    ],
                    "safetyNotice": "检修前停机、断电、挂牌上锁，确认能量隔离。",
                },
            ),
        )
        try:
            response = client.post(
                "/v1/diagnose",
                json={"equipmentId": "1", "mockScenario": "GEAR_TOOTH_082"},
            )
            body = response.json()
            self.assertEqual(response.status_code, 200)
            self.assertEqual(body["status"], "OK")
            self.assertEqual(body["source"], "MODEL")
            self.assertEqual(body["confidence"], 0.82)
            self.assertTrue(body["mechanism"]["mock"])
            self.assertTrue(body["llmCalled"])
            self.assertFalse(body["retryable"])
            self.assertLessEqual(len(body["analysis"]), 300)
            self.assertLessEqual(len(body["suggestionText"]), 300)
        finally:
            client.__exit__(None, None, None)

    def test_low_confidence_mock_is_recorded_only(self) -> None:
        app, client = _qa_client(mechanism_mode="mock")
        try:
            body = client.post(
                "/v1/diagnose",
                json={"equipmentId": "1", "mockScenario": "GEAR_TOOTH_055"},
            ).json()
            self.assertEqual(body["status"], "NO_MECHANISM")
            self.assertEqual(body["confidenceLabel"], "RECORDED")
            self.assertFalse(body["llmCalled"])
            self.assertFalse(body["retryable"])
        finally:
            client.__exit__(None, None, None)

    def test_rules_failure_is_failed_not_ok(self) -> None:
        app, client = _qa_client()
        service = app.state.ai_service
        original = service._actions_for
        service._actions_for = lambda _mechanism, _equipment: []
        try:
            body = client.post(
                "/v1/diagnose",
                json={
                    "equipmentId": "1",
                    "condition": "30HZ",
                    "telemetry": [
                        {
                            "paramCode": "VIB",
                            "value": 92,
                            "thresholdValue": 80,
                        }
                    ],
                },
            ).json()
            self.assertEqual(body["status"], "FAILED")
            self.assertTrue(body["degraded"])
            self.assertTrue(body["retryable"])
            self.assertIn("AI 生成失败", body["degradedReason"])
        finally:
            service._actions_for = original
            client.__exit__(None, None, None)

    def test_llm_timeout_is_not_retried_and_degrades(self) -> None:
        app, client = _qa_client(
            mechanism_mode="mock",
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
            llm_max_retries=2,
        )
        import httpx

        calls = []

        def handler(request):
            calls.append(1)
            raise httpx.ReadTimeout("timeout", request=request)

        _install_llm(app, handler)
        try:
            body = client.post(
                "/v1/diagnose",
                json={"equipmentId": "1", "mockScenario": "GEAR_TOOTH_082"},
            ).json()
            self.assertEqual(body["status"], "DEGRADED")
            self.assertEqual(body["source"], "RULES")
            self.assertTrue(body["retryable"])
            self.assertTrue(body["llmCalled"])
            self.assertIn("AI 生成失败", body["degradedReason"])
            self.assertEqual(body["degradedReasonCode"], "LLM_TIMEOUT")
            self.assertEqual(len(calls), 1)  # no retry after timeout
        finally:
            client.__exit__(None, None, None)

    def test_circuit_open_failure_log_does_not_claim_llm_call(self) -> None:
        """P2-2: OPEN circuit sends no HTTP request, so logs must say false.

        The response body already propagated ``LLMResult.request_sent``; the
        failure log used to hard-code ``llmCalled=true``, which made audit
        metadata from the AI side look like a real model call.
        """
        app, client = _qa_client(
            mechanism_mode="mock",
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
            llm_circuit_failures=1,
        )
        import httpx

        calls = []

        def handler(request):
            calls.append(1)
            return _content(
                httpx,
                {
                    "analysis": "不应被调用的模型输出",
                    "suggestions": [
                        {
                            "action": "巡检",
                            "object": "1#设备",
                            "frequency": "每 8 小时 1 次",
                            "deadline": "当班内",
                        }
                    ],
                },
            )

        _install_llm(app, handler)
        breaker = app.state.ai_service.llm.breakers["qwen"]
        breaker.failures = breaker.threshold
        breaker.opened_at = time.monotonic()
        try:
            with self.assertLogs("pdm.ai", level="INFO") as captured:
                body = client.post(
                    "/v1/diagnose",
                    json={"equipmentId": "1", "mockScenario": "GEAR_TOOTH_082"},
                ).json()
            self.assertEqual(body["status"], "DEGRADED")
            self.assertEqual(body["degradedReasonCode"], "LLM_UNAVAILABLE")
            self.assertFalse(body["llmCalled"])
            self.assertEqual(calls, [])
            records = []
            for line in captured.output:
                start = line.find("{")
                if start < 0:
                    continue
                try:
                    records.append(json.loads(line[start:]))
                except json.JSONDecodeError:
                    continue
            failed = [
                record
                for record in records
                if record.get("event") == "ai_diagnose_model_failed"
            ]
            self.assertTrue(failed)
            self.assertFalse(failed[0]["llmCalled"])
            self.assertFalse(
                any(
                    record.get("event") == "ai_diagnose_model_ok"
                    for record in records
                )
            )
        finally:
            client.__exit__(None, None, None)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class LLMBudgetTest(unittest.TestCase):
    def test_total_budget_stops_failover(self) -> None:
        from app.config import Settings
        from app.llm import LLMRouter

        settings = Settings(
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-qwen",
            llm_model="qwen-test",
            llm_backup_base_url="https://deepseek.invalid/v1/chat/completions",
            llm_backup_api_key="secret-deepseek",
            llm_backup_model="deepseek-test",
            llm_total_budget_seconds=0.08,
        )
        router = LLMRouter(settings, sleep=_no_sleep)
        calls = []

        async def slow_call(*args, **kwargs):
            calls.append(1)
            await asyncio.sleep(0.05)
            return False, "", "TIMEOUT", 50

        router._call_once = slow_call  # type: ignore[assignment]
        started = time.monotonic()
        result = asyncio.run(
            router.chat([{"role": "user", "content": "hello"}])
        )
        elapsed = time.monotonic() - started
        self.assertFalse(result.ok)
        self.assertEqual(result.error_code, "TIMEOUT")
        self.assertLessEqual(len(calls), 2)
        self.assertLess(elapsed, 0.5, f"budget exceeded: {elapsed:.3f}s")


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class CitationWhitelistTest(unittest.TestCase):
    def _qa(self, answer, citations_field=None):
        app, client = _qa_client(
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
        )
        import httpx

        payload = {"answer": answer}
        if citations_field is not None:
            payload["citations"] = citations_field
        _install_llm(app, lambda _request: _content(httpx, payload))
        try:
            return client.post(
                "/v1/qa",
                json={
                    "question": "轴承温度高怎么处理",
                    "knowledgeBaseIds": ["rotating-equipment"],
                    "webEnabled": False,
                },
            ).json()
        finally:
            client.__exit__(None, None, None)

    def test_invented_source_degrades_to_real_excerpt(self) -> None:
        body = self._qa(
            "根据 KB-P1-001，轴承温度高时应直接带电拆检。",
        )
        self.assertEqual(body["status"], "DEGRADED")
        self.assertEqual(body["source"], "RAG")
        self.assertEqual(body["degradedReasonCode"], "CITATION_OUT_OF_SCOPE")
        self.assertTrue(body["retryable"])
        self.assertNotIn("KB-P1-001", body["answer"])
        self.assertTrue(body["citations"])
        self.assertEqual(body["citations"][0]["sourceId"], "KB-ROT-001")
        self.assertIn("KB-ROT-001", body["answer"])

    def test_model_citation_list_is_filtered_or_degrades(self) -> None:
        body = self._qa(
            "轴承温度高应复测并检查润滑。",
            citations_field=[{"sourceId": "KB-FAKE-999"}],
        )
        self.assertEqual(body["status"], "DEGRADED")
        self.assertEqual(body["degradedReasonCode"], "CITATION_OUT_OF_SCOPE")
        self.assertFalse(
            any(item["sourceId"] == "KB-FAKE-999" for item in body["citations"])
        )


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class WebAndLimitsTest(unittest.TestCase):
    def test_web_enabled_is_rejected_for_qa_and_search(self) -> None:
        app, client = _qa_client()
        try:
            for path, payload in (
                ("/v1/qa", {"question": "轴承温度高", "webEnabled": True}),
                ("/v1/rag/search", {"query": "轴承", "webEnabled": True}),
            ):
                response = client.post(path, json=payload)
                self.assertEqual(response.status_code, 400, path)
                self.assertEqual(response.json()["code"], "WEB_DISABLED")
        finally:
            client.__exit__(None, None, None)

    def test_documents_are_limited_to_five_and_400_chars(self) -> None:
        app, client = _qa_client()
        try:
            documents = [
                {"sourceId": f"KB-X-{i}", "text": "轴承 " + ("x" * 20)}
                for i in range(6)
            ]
            response = client.post(
                "/v1/qa",
                json={"question": "轴承", "documents": documents},
            )
            self.assertEqual(response.status_code, 422)
            response = client.post(
                "/v1/qa",
                json={
                    "question": "轴承",
                    "documents": [
                        {"sourceId": "KB-X-1", "text": "x" * 401}
                    ],
                },
            )
            self.assertEqual(response.status_code, 422)
        finally:
            client.__exit__(None, None, None)

    def test_chunk_id_matches_backend_one_based_whitelist(self) -> None:
        app, client = _qa_client()
        try:
            body = client.post(
                "/v1/qa",
                json={
                    "question": "轴承温度高怎么处理",
                    "knowledgeBaseIds": ["rotating-equipment"],
                    "documents": [
                        {
                            "sourceId": "KB-ROT-001",
                            "title": "旋转设备振动与轴承劣化判断",
                            "text": "轴承温度高应复测温度与振动并检查润滑。",
                            "knowledgeBaseId": "rotating-equipment",
                        }
                    ],
                },
            ).json()
            self.assertTrue(body["citations"])
            self.assertEqual(body["citations"][0]["chunkId"], "KB-ROT-001#1")
        finally:
            client.__exit__(None, None, None)

    def test_request_document_is_searchable(self) -> None:
        app, client = _qa_client()
        try:
            body = client.post(
                "/v1/qa",
                json={
                    "question": "唯一词ZQ11 如何处理",
                    "knowledgeBaseIds": ["inline"],
                    "documents": [
                        {
                            "sourceId": "KB-INLINE-9",
                            "title": "临时",
                            "text": "唯一词ZQ11 轴承温度处理：先停机确认，再检查润滑。",
                            "knowledgeBaseId": "inline",
                        }
                    ],
                },
            ).json()
            self.assertFalse(body["noHit"])
            self.assertEqual(body["citations"][0]["sourceId"], "KB-INLINE-9")
        finally:
            client.__exit__(None, None, None)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class MetadataOnlyLoggingTest(unittest.TestCase):
    def test_logs_do_not_contain_question_or_answer(self) -> None:
        app, client = _qa_client(
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="secret-test-key",
            llm_model="qwen-test",
        )
        import httpx

        question_text = "轴承温度高怎么处理"
        marker_answer = "唯一回答标记AZ-778899"
        _install_llm(
            app,
            lambda _request: _content(
                httpx,
                {"answer": f"{marker_answer} 参考来源：KB-ROT-001"},
            ),
        )
        try:
            with self.assertLogs("pdm.ai", level="INFO") as captured:
                response = client.post(
                    "/v1/qa",
                    json={
                        "question": question_text,
                        "knowledgeBaseIds": ["rotating-equipment"],
                    },
                )
            self.assertEqual(response.status_code, 200)
            rendered = "\n".join(captured.output)
            self.assertNotIn(question_text, rendered)
            self.assertNotIn(marker_answer, rendered)
            self.assertNotIn("secret-test-key", rendered)
            self.assertIn("answerLength", rendered)
            self.assertIn("citationIds", rendered)
        finally:
            client.__exit__(None, None, None)


if __name__ == "__main__":
    unittest.main()
