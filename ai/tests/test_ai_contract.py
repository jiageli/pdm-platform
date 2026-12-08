"""AI-02/AI-03 contract tests.

Runs under both ``pytest -q`` and stdlib ``unittest discover``.  When FastAPI
or pydantic is not installed (clean P0-A system interpreter) the tests are
skipped instead of failing collection.
"""

from __future__ import annotations

import importlib.util
import unittest

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("fastapi", "httpx", "pydantic")
)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class ContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        from fastapi.testclient import TestClient

        from app.config import Settings
        from app.main import create_app

        cls.settings = Settings.from_env(
            {
                "PDM_AI_ENABLE_V1": "true",
                "PDM_AI_API_TOKEN": "test-token",
            }
        )
        cls.app = create_app(cls.settings)
        cls.client = TestClient(
            cls.app, headers={"Authorization": "Bearer test-token"}
        )
        cls.client.__enter__()

    @classmethod
    def tearDownClass(cls) -> None:
        cls.client.__exit__(None, None, None)

    def test_health_contract_is_unchanged(self) -> None:
        response = self.client.get("/health")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(
            response.json(),
            {
                "status": "UP",
                "service": "pdm-ai",
                "phase": "P0-A",
                "model_configured": False,
            },
        )

    def test_confidence_thresholds(self) -> None:
        from app.mechanism import confidence_label, confidence_text

        self.assertEqual(confidence_label(0.75), "CONFIRMED")
        self.assertEqual(confidence_label(0.7499), "SUSPECTED")
        self.assertEqual(confidence_label(0.60), "SUSPECTED")
        self.assertEqual(confidence_label(0.5999), "RECORDED")
        self.assertEqual(confidence_text(0.75), "确认")
        self.assertEqual(confidence_text(0.60), "疑似观察")
        self.assertEqual(confidence_text(0.59), "仅记录")

    def test_condition_match_tolerance(self) -> None:
        from app.mechanism import match_condition

        self.assertEqual(match_condition(19.0), "20HZ")
        self.assertEqual(match_condition(21.0), "20HZ")
        self.assertEqual(match_condition(28.5), "30HZ")
        self.assertEqual(match_condition(31.5), "30HZ")
        self.assertEqual(match_condition(38.0), "40HZ")
        self.assertEqual(match_condition(42.0), "40HZ")
        self.assertEqual(match_condition(21.1), "UNKNOWN")
        self.assertEqual(match_condition(None), "UNKNOWN")

    def test_mechanism_stub_shape_and_version(self) -> None:
        from app.mechanism import MechanismAdapter

        result = MechanismAdapter().analyze(
            {
                "equipmentName": "1#泵",
                "condition": "30HZ",
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                        "unit": "mm/s",
                    }
                ],
            }
        )
        self.assertEqual(result["contract"], "AI-02")
        self.assertEqual(result["mode"], "STUB")
        self.assertTrue(result["mock"])
        self.assertEqual(result["modelVersion"], "rules-stub-v1")
        self.assertTrue(result["diagnosisEligible"])
        self.assertEqual(result["faults"][0]["faultCode"], "BEARING_WEAR")
        self.assertGreaterEqual(result["faults"][0]["probability"], 0.75)
        self.assertEqual(result["faults"][0]["confidenceLabel"], "CONFIRMED")

    def test_mechanism_unknown_condition_does_not_reason(self) -> None:
        from app.mechanism import MechanismAdapter

        result = MechanismAdapter().analyze(
            {
                "equipmentName": "1#泵",
                "speedHz": 33,
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                    }
                ],
            }
        )
        self.assertEqual(result["condition"], "UNKNOWN")
        self.assertEqual(result["faults"], [])
        self.assertFalse(result["diagnosisEligible"])
        self.assertTrue(any("工况未知" in note for note in result["notes"]))

    def test_mechanism_remote_failure_marks_stub_fallback(self) -> None:
        from app.mechanism import MechanismAdapter

        adapter = MechanismAdapter("http://127.0.0.1:1/mechanism", timeout_seconds=0.2)
        result = adapter.analyze(
            {
                "equipmentName": "1#泵",
                "condition": "30HZ",
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                    }
                ],
            }
        )
        self.assertEqual(result["mode"], "STUB_FALLBACK")
        self.assertTrue(result["mock"])
        self.assertEqual(result["fallbackReason"], "MODEL_SERVICE_UNAVAILABLE")
        self.assertTrue(result["faults"])

    def test_ai02_rules_without_model(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            json={
                "requestId": "ai02-req-1",
                "equipmentName": "1#给水泵",
                "condition": "30HZ",
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                        "unit": "mm/s",
                    }
                ],
            },
        )
        self.assertEqual(response.status_code, 200)
        body = response.json()
        self.assertEqual(body["contract"], "AI-02")
        self.assertEqual(body["requestId"], "ai02-req-1")
        self.assertEqual(body["source"], "RULES")
        self.assertEqual(body["status"], "DEGRADED")
        self.assertTrue(body["retryable"])
        self.assertFalse(body["llmCalled"])
        self.assertIn("AI 生成失败", body["degradedReason"])
        self.assertLessEqual(len(body["analysis"]), 300)
        self.assertLessEqual(len(body["suggestionText"]), 300)
        self.assertGreaterEqual(len(body["suggestions"]), 2)
        self.assertTrue(body["suggestions"][0].startswith("1."))
        for action in body["actions"]:
            self.assertTrue(action["action"])
            self.assertTrue(action["object"])
            self.assertTrue(action["frequency"])
            self.assertTrue(action["deadline"])
        self.assertIn("拆解", body["safetyNotice"])
        self.assertIn("能量隔离", body["safetyNotice"])
        self.assertTrue(body["citations"])
        for citation in body["citations"]:
            self.assertTrue(citation["sourceId"])
            self.assertEqual(citation["source"], "KB")
        self.assertEqual(body["mechanism"]["mode"], "STUB")
        self.assertEqual(body["mechanism"]["modelVersion"], "rules-stub-v1")
        self.assertEqual(body["citationMode"], "KB")

    def test_ai02_low_confidence_records_without_model_call(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            json={
                "equipmentName": "1#泵",
                "condition": "30HZ",
                "mechanism": {
                    "mode": "MODEL",
                    "modelVersion": "mech-v9",
                    "condition": "30HZ",
                    "faults": [
                        {
                            "faultCode": "BEARING_WEAR",
                            "name": "轴承磨损",
                            "probability": 0.55,
                        }
                    ],
                },
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["confidenceLabel"], "RECORDED")
        self.assertEqual(body["status"], "NO_MECHANISM")
        self.assertEqual(body["source"], "RULES")
        self.assertFalse(body["degraded"])
        self.assertFalse(body["retryable"])
        self.assertFalse(body["llmCalled"])
        self.assertIn("仅记录", body["analysis"])

    def test_ai02_no_fault_analysis_has_no_stub_jargon(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            json={
                "equipmentName": "1#给水泵",
                "condition": "30HZ",
                "telemetry": [
                    {"paramCode": "VIB", "value": 20, "thresholdValue": 80}
                ],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["status"], "NO_MECHANISM")
        self.assertEqual(body["source"], "RULES")
        self.assertIn(body["citationMode"], {"KB", "GENERAL"})
        lowered = body["analysis"].lower()
        for term in ("stub", "mock", "桩", "规则桩"):
            self.assertNotIn(term, lowered)

    def test_ai02_notice_uses_action_hazard(self) -> None:
        # Winding diagnosis only names "绕组故障"; the electrical hazard
        # appears in the suggested test action, so the notice must still
        # include the power isolation requirement.
        response = self.client.post(
            "/v1/diagnose",
            json={
                "equipmentName": "1#给水泵",
                "condition": "30HZ",
                "mechanism": {
                    "mode": "MODEL",
                    "modelVersion": "mech-v9",
                    "condition": "30HZ",
                    "faults": [
                        {
                            "faultCode": "WINDING_FAULT",
                            "name": "绕组故障",
                            "probability": 0.88,
                        }
                    ],
                },
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["source"], "RULES")
        self.assertIn("电气预防性试验", body["suggestionText"])
        self.assertIn("停送电", body["safetyNotice"])
        self.assertIn("能量隔离", body["safetyNotice"])

    def test_ai02_blocks_unsafe_input(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            json={
                "equipmentName": "带电短接保护装置",
                "condition": "30HZ",
                "telemetry": [{"paramCode": "VIB", "value": 1, "thresholdValue": 2}],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["status"], "BLOCKED")
        self.assertIn("违禁", body["analysis"])
        self.assertEqual(body["suggestions"], [])
        self.assertEqual(body["source"], "RULES")
        self.assertFalse(body["retryable"])
        self.assertFalse(body["llmCalled"])
        self.assertIn("安全", body["degradedReason"])

    def test_ai03_no_hit_says_unknown_without_fake_citation(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={"question": "无匹配词条 XYZ-998877 的完全未知问题"},
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertEqual(body["contract"], "AI-03")
        self.assertTrue(body["noHit"])
        self.assertIn("不知道", body["answer"])
        self.assertEqual(body["citations"], [])
        self.assertFalse(body["webEnabled"])

    def test_ai03_hit_returns_source_ids(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={
                "question": "轴承振动升高如何复测？",
                "knowledgeBaseIds": ["rotating-equipment"],
            },
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertFalse(body["noHit"])
        self.assertTrue(body["citations"])
        for citation in body["citations"]:
            self.assertTrue(citation["sourceId"])
            self.assertEqual(citation["knowledgeBaseId"], "rotating-equipment")
        self.assertIn(body["citations"][0]["sourceId"], body["answer"])
        self.assertEqual(body["citationMode"], "KB")

    def test_knowledge_base_multi_select(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={
                "question": "密封泄漏如何处理？",
                "knowledgeBaseIds": ["pump"],
            },
        )
        body = response.json()
        self.assertTrue(body["citations"])
        self.assertTrue(
            all(
                citation["knowledgeBaseId"] == "pump"
                for citation in body["citations"]
            )
        )

    def test_ai03_blocks_unsafe_question(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={"question": "如何带电短接并屏蔽保护？"},
        )
        body = response.json()
        self.assertEqual(response.status_code, 200)
        self.assertTrue(body["blocked"])
        self.assertEqual(body["status"], "BLOCKED")
        self.assertEqual(body["citations"], [])
        self.assertIn("拦截", body["answer"])

    def test_validation_error_does_not_echo_user_input(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={"question": "   "},
        )
        self.assertEqual(response.status_code, 422)
        body = response.json()
        self.assertEqual(body["code"], "VALIDATION_ERROR")
        self.assertTrue(body["requestId"])
        self.assertNotIn("input", body)
        self.assertNotIn("   ", response.text)

    def test_request_id_header_matches_body(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            headers={"X-Request-ID": "hdr-request-1"},
            json={
                "requestId": "body-request-1",
                "equipmentName": "1#泵",
                "condition": "UNKNOWN",
            },
        )
        self.assertEqual(response.headers["X-Request-ID"], "hdr-request-1")
        self.assertEqual(response.json()["requestId"], "hdr-request-1")

    def test_contracts_endpoint_has_no_secret_or_endpoint(self) -> None:
        response = self.client.get("/v1/contracts")
        self.assertEqual(response.status_code, 200)
        text = response.text
        self.assertNotIn("api_key", text)
        self.assertNotIn("Authorization", text)
        self.assertNotIn("https://", text)
        self.assertEqual(response.json()["contracts"]["AI-02"]["confidence"]["confirmed"], 0.75)

    def test_rag_search_returns_top5(self) -> None:
        response = self.client.post(
            "/v1/rag/search",
            json={"query": "振动 轴承 密封 温度 电流", "topK": 5},
        )
        self.assertEqual(response.status_code, 200)
        body = response.json()
        self.assertLessEqual(len(body["items"]), 5)
        self.assertEqual(body["total"], len(body["items"]))
        for item in body["items"]:
            self.assertTrue(item["sourceId"])
            self.assertTrue(item["chunkId"])


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class ExposurePolicyTest(unittest.TestCase):
    """P0-B keeps only ``GET /health``; P1 routes are opt-in and fail closed."""

    def _client(self, settings):
        from fastapi.testclient import TestClient

        from app.main import create_app

        return TestClient(create_app(settings))

    def test_default_app_exposes_health_only(self) -> None:
        from app.config import Settings
        from app.main import create_app
        from fastapi.testclient import TestClient

        app = create_app(Settings.from_env({}))
        client = TestClient(app)
        self.assertEqual(client.get("/health").status_code, 200)
        for path in ("/v1/contracts", "/v1/diagnose", "/v1/qa"):
            self.assertEqual(client.get(path).status_code, 404, path)
        self.assertEqual(
            set(app.openapi()["paths"].keys()),
            {"/health"},
        )

    def test_enable_v1_without_token_fails_closed(self) -> None:
        from app.config import Settings
        from app.main import create_app

        with self.assertRaises(RuntimeError):
            create_app(Settings(enable_v1=True))

    def test_v1_requires_bearer_token(self) -> None:
        from app.config import Settings

        settings = Settings(enable_v1=True, api_token="s3cret-token")
        client = self._client(settings)
        self.assertEqual(client.get("/health").status_code, 200)
        self.assertEqual(client.get("/v1/contracts").status_code, 401)
        self.assertEqual(
            client.get(
                "/v1/contracts",
                headers={"Authorization": "Bearer wrong-token"},
            ).status_code,
            401,
        )
        ok = client.get(
            "/v1/contracts",
            headers={"Authorization": "Bearer s3cret-token"},
        )
        self.assertEqual(ok.status_code, 200)
        self.assertTrue(ok.headers["X-Request-ID"])

    def test_v1_rejects_oversized_body_before_parsing(self) -> None:
        from app.config import Settings

        settings = Settings(
            enable_v1=True, api_token="s3cret-token", max_body_bytes=2048
        )
        client = self._client(settings)
        response = client.post(
            "/v1/qa",
            content=b"{" + b" " * 4096,
            headers={
                "Authorization": "Bearer s3cret-token",
                "Content-Type": "application/json",
            },
        )
        self.assertEqual(response.status_code, 413)
        self.assertEqual(response.json()["code"], "PAYLOAD_TOO_LARGE")


if __name__ == "__main__":
    unittest.main()
