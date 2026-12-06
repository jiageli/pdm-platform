"""P2 AI readiness tests.

P2 keeps the P1 AI-02/AI-03 behaviour but renames the mechanism switch to
``PDM_MODEL_MODE`` in the delivery contract and requires every mock/stub to be
identifiable with a version.  These tests pin that compatibility layer and the
truthful ``/v1/contracts`` capability projection.  They use the rule stub and
an HTTP mock transport only; no trained model is contacted here.
"""

from __future__ import annotations

import importlib.util
import unittest

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("fastapi", "httpx", "pydantic")
)


class ModelModeCompatibilityTest(unittest.TestCase):
    """The P2 env name is an alias; the explicit P1 name still wins."""

    def test_p2_model_mode_remote_is_accepted(self) -> None:
        from app.config import Settings

        settings = Settings.from_env(
            {
                "PDM_MODEL_MODE": "remote",
                "PDM_MODEL_SERVICE_URL": "http://mechanism.invalid/predict",
            }
        )
        self.assertEqual(settings.normalized_mechanism_mode, "remote")
        capability = settings.capabilities()["mechanism"]
        self.assertEqual(capability["mode"], "MODEL")
        self.assertEqual(capability["requestMode"], "remote")
        self.assertFalse(capability["mock"])
        self.assertIsNone(capability["modelVersion"])
        self.assertIsNone(capability["mockVersion"])
        self.assertEqual(capability["fallbackVersion"], "rules-stub-v1")

    def test_p1_mode_takes_precedence_over_p2_alias(self) -> None:
        from app.config import Settings

        settings = Settings.from_env(
            {
                "PDM_MECHANISM_MODE": "stub",
                "PDM_MODEL_MODE": "remote",
                "PDM_MODEL_SERVICE_URL": "http://mechanism.invalid/predict",
            }
        )
        self.assertEqual(settings.normalized_mechanism_mode, "stub")

    def test_unknown_model_mode_falls_back_to_stub(self) -> None:
        from app.config import Settings

        settings = Settings.from_env({"PDM_MODEL_MODE": "trained"})
        self.assertEqual(settings.normalized_mechanism_mode, "stub")
        capability = settings.capabilities()["mechanism"]
        self.assertTrue(capability["mock"])
        self.assertEqual(capability["mockVersion"], "rules-stub-v1")

    def test_remote_mode_without_url_is_still_stub(self) -> None:
        from app.config import Settings

        settings = Settings.from_env({"PDM_MODEL_MODE": "remote"})
        capability = settings.capabilities()["mechanism"]
        # No endpoint means there is no real integration to advertise.
        self.assertEqual(capability["mode"], "STUB")
        self.assertTrue(capability["mock"])
        self.assertEqual(capability["modelVersion"], "rules-stub-v1")

    def test_stub_mode_cannot_be_relabelled_non_mock(self) -> None:
        from app.mechanism import MechanismAdapter
        from app.schemas import MechanismResult

        # pydantic fills ``mock=False`` when the caller omits it; the
        # normalizer must still honour "STUB means mock=true".
        supplied = MechanismResult(
            mode="STUB",
            modelVersion="rules-stub-v1",
            condition="30HZ",
            faults=[{"faultCode": "BEARING_WEAR", "probability": 0.8}],
        ).model_dump()
        self.assertFalse(supplied["mock"])
        normalized = MechanismAdapter.normalize(supplied)
        self.assertTrue(normalized["mock"])
        self.assertEqual(normalized["source"], "RULE_STUB")

    def test_health_contract_is_not_changed_by_p2_mode(self) -> None:
        from app.main import health_payload
        from app.config import Settings

        payload = health_payload(
            Settings.from_env(
                {
                    "PDM_MODEL_MODE": "remote",
                    "PDM_MODEL_SERVICE_URL": "http://mechanism.invalid/predict",
                }
            )
        )
        self.assertEqual(
            set(payload),
            {"status", "service", "phase", "model_configured"},
        )
        self.assertEqual(payload["phase"], "P0-A")


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class P2ContractProjectionTest(unittest.TestCase):
    def _client(self, env: dict[str, str]):
        from fastapi.testclient import TestClient

        from app.config import Settings
        from app.main import create_app

        settings = Settings.from_env(
            {
                **env,
                "PDM_AI_ENABLE_V1": "true",
                "PDM_AI_API_TOKEN": "p2-test-token",
            }
        )
        app = create_app(settings)
        client = TestClient(
            app, headers={"Authorization": "Bearer p2-test-token"}
        )
        client.__enter__()
        self.addCleanup(client.__exit__, None, None, None)
        return client

    def test_stub_contract_exposes_mock_version(self) -> None:
        client = self._client({})
        body = client.get("/v1/contracts").json()
        mechanism = body["capabilities"]["mechanism"]
        self.assertEqual(mechanism["requestMode"], "stub")
        self.assertEqual(mechanism["mode"], "STUB")
        self.assertTrue(mechanism["mock"])
        self.assertEqual(mechanism["modelVersion"], "rules-stub-v1")
        self.assertEqual(mechanism["mockVersion"], "rules-stub-v1")

    def test_remote_contract_does_not_claim_mock_or_placeholder_version(self) -> None:
        client = self._client(
            {
                "PDM_MODEL_MODE": "remote",
                "PDM_MODEL_SERVICE_URL": "http://mechanism.invalid/predict",
            }
        )
        response = client.get("/v1/contracts")
        self.assertEqual(response.status_code, 200)
        mechanism = response.json()["capabilities"]["mechanism"]
        self.assertFalse(mechanism["mock"])
        self.assertIsNone(mechanism["modelVersion"])
        self.assertIsNone(mechanism["mockVersion"])
        # The configured endpoint is never echoed, even as a capability.
        self.assertNotIn("mechanism.invalid", response.text)
        self.assertNotIn("http://", response.text)

    def test_stub_diagnosis_labels_mechanism_mock_and_version(self) -> None:
        client = self._client({})
        response = client.post(
            "/v1/diagnose",
            json={
                "requestId": "p2-stub-1",
                "equipmentName": "1#给水泵",
                "condition": "30HZ",
                "telemetry": [
                    {
                        "paramCode": "VIB",
                        "value": 92,
                        "thresholdValue": 80,
                    }
                ],
            },
        )
        self.assertEqual(response.status_code, 200)
        body = response.json()
        self.assertEqual(body["status"], "DEGRADED")  # LLM not configured
        self.assertIn("AI 生成失败", body["degradedReason"])
        self.assertEqual(body["mechanism"]["mode"], "STUB")
        self.assertTrue(body["mechanism"]["mock"])
        self.assertEqual(body["mechanism"]["modelVersion"], "rules-stub-v1")
        self.assertEqual(body["source"], "RULES")
        self.assertFalse(body["llmCalled"])

    def test_mock_fixture_is_never_reported_as_real_model(self) -> None:
        client = self._client({"PDM_MECHANISM_MODE": "mock"})
        body = client.post(
            "/v1/diagnose",
            json={
                "requestId": "p2-mock-1",
                "equipmentName": "2#磨煤机",
                "condition": "30HZ",
                "mockScenario": "GEAR_TOOTH_082",
            },
        ).json()
        self.assertTrue(body["mechanism"]["mock"])
        self.assertEqual(body["mechanism"]["mode"], "STUB")
        self.assertEqual(body["mechanism"]["faults"][0]["faultCode"], "GEAR_TOOTH_BREAKAGE")


if __name__ == "__main__":
    unittest.main()
