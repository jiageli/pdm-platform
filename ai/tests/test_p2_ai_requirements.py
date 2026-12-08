"""P2 delivery-contract coverage for the AI service.

The P2 platform work keeps the P1 AI-02/AI-03 surface and adds explicit
delivery requirements from ``requirement.md``:

* Qwen primary / DeepSeek backup with 10 s timeout, 2 retries and a circuit
  breaker;
* ``MODEL_SERVICE_URL`` / ``PDM_MODEL_MODE`` remote-mechanism adapter, with
  stub/remote never conflated;
* AI-02 analysis and suggestions capped at 300 characters, every action with
  action/object/frequency/deadline, and citations or 通用建议;
* AI-03 answer + source IDs, multi-knowledge-base selection, web off by
  default;
* safety notices for power isolation, disassembly, work at height and
  confined spaces;
* bounded knowledge-directory loading (no unbounded whole-corpus read).

The model paths below use ``httpx.MockTransport`` or a loopback HTTP server;
no trained model or external provider is contacted.  This file is collected by
both ``pytest`` and ``python -m unittest discover``.
"""

from __future__ import annotations

import asyncio
import importlib.util
import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import Any

DEPS = all(
    importlib.util.find_spec(name) is not None
    for name in ("fastapi", "httpx", "pydantic")
)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class LLMRoutingP2Test(unittest.TestCase):
    def test_qwen_primary_deepseek_backup_defaults(self) -> None:
        from app.config import Settings
        from app.llm import LLMRouter

        settings = Settings.from_env(
            {
                "PDM_QWEN_BASE_URL": "https://qwen.invalid/v1/chat/completions",
                "PDM_QWEN_API_KEY": "test-qwen-key",
                "PDM_QWEN_MODEL": "qwen-test-model",
                "PDM_DEEPSEEK_BASE_URL": "https://deepseek.invalid/v1/chat/completions",
                "PDM_DEEPSEEK_API_KEY": "test-deepseek-key",
                "PDM_DEEPSEEK_MODEL": "deepseek-test-model",
            }
        )
        router = LLMRouter(settings)
        self.assertEqual([p.name for p in router.providers], ["qwen", "deepseek"])
        self.assertEqual([p.timeout_seconds for p in router.providers], [10.0, 10.0])
        self.assertEqual([p.max_retries for p in router.providers], [2, 2])
        circuit = router.snapshot()["providers"][0]["circuit"]
        self.assertEqual(circuit["state"], "CLOSED")
        self.assertEqual(circuit["cooldownSeconds"], 60.0)
        self.assertEqual(settings.llm_circuit_failures, 3)

    def test_failure_returns_rules_with_ai_generation_failed(self) -> None:
        import httpx

        from app.config import Settings
        from app.llm import LLMRouter
        from app.router import AIService
        from app.schemas import DiagnosisRequest

        settings = Settings(
            llm_base_url="https://qwen.invalid/v1/chat/completions",
            llm_api_key="test-key",
            llm_model="qwen-test-model",
            llm_max_retries=0,
        )
        router = LLMRouter(
            settings,
            transport=httpx.MockTransport(
                lambda _request: httpx.Response(503, json={"error": "busy"})
            ),
            sleep=lambda _seconds: asyncio.sleep(0),
        )
        service = AIService(settings=settings, llm_router=router)
        response = asyncio.run(
            service.diagnose(
                DiagnosisRequest(
                    requestId="p2-llm-failure",
                    equipmentName="1#给水泵",
                    condition="30HZ",
                    telemetry=[
                        {"paramCode": "VIB", "value": 92, "thresholdValue": 80}
                    ],
                )
            )
        )
        self.assertEqual(response.status, "DEGRADED")
        self.assertEqual(response.source, "RULES")
        self.assertIn("AI 生成失败", response.degradedReason or "")
        self.assertTrue(response.retryable)
        self.assertTrue(response.llmCalled)
        self.assertGreaterEqual(len(response.suggestions), 2)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class RemoteMechanismP2Test(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        class Handler(BaseHTTPRequestHandler):
            response_body: dict[str, Any] = {}

            def do_POST(self) -> None:  # noqa: N802 - stdlib callback name
                length = int(self.headers.get("Content-Length") or 0)
                if length:
                    self.rfile.read(length)
                body = json.dumps(self.response_body).encode("utf-8")
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def log_message(self, _format: str, *args: Any) -> None:
                return

        cls.handler = Handler
        cls.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        cls.thread = threading.Thread(target=cls.server.serve_forever, daemon=True)
        cls.thread.start()
        cls.url = f"http://127.0.0.1:{cls.server.server_address[1]}/predict"

    @classmethod
    def tearDownClass(cls) -> None:
        cls.server.shutdown()
        cls.server.server_close()
        cls.thread.join(timeout=5)

    def _adapter(self):
        from app.mechanism import MechanismAdapter

        return MechanismAdapter(self.url, timeout_seconds=2.0, mode="remote")

    def test_remote_response_is_normalized_and_not_mock(self) -> None:
        self.handler.response_body = {
            "mode": "MODEL",
            "modelVersion": "mech-p2-v9",
            "condition": "30HZ",
            "faults": [
                {"faultCode": "BEARING_WEAR", "name": "轴承磨损", "probability": 0.91},
                {"faultCode": "MISALIGNMENT", "name": "对中不良", "probability": 0.70},
            ],
        }
        result = self._adapter().analyze(
            {"equipmentName": "1#泵", "condition": "30HZ", "telemetry": []}
        )
        self.assertEqual(result["contract"], "AI-02")
        self.assertEqual(result["mode"], "MODEL")
        self.assertFalse(result["mock"])
        self.assertEqual(result["modelVersion"], "mech-p2-v9")
        self.assertEqual(result["condition"], "30HZ")
        self.assertEqual(
            [item["faultCode"] for item in result["faults"]],
            ["BEARING_WEAR", "MISALIGNMENT"],
        )
        self.assertTrue(result["diagnosisEligible"])

    def test_remote_stub_is_reported_as_mock(self) -> None:
        self.handler.response_body = {
            "mode": "STUB",
            "modelVersion": "remote-rules-v3",
            "mock": True,
            "condition": "30HZ",
            "faults": [
                {"faultCode": "SEAL_LEAK", "name": "密封泄漏", "probability": 0.80}
            ],
        }
        result = self._adapter().analyze(
            {"equipmentName": "2#泵", "condition": "30HZ", "telemetry": []}
        )
        self.assertEqual(result["mode"], "STUB")
        self.assertTrue(result["mock"])
        self.assertEqual(result["modelVersion"], "remote-rules-v3")


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class AI02P2ContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        from fastapi.testclient import TestClient

        from app.config import Settings
        from app.main import create_app

        settings = Settings.from_env(
            {
                "PDM_AI_ENABLE_V1": "true",
                "PDM_AI_API_TOKEN": "p2-ai-test-token",
            }
        )
        cls.client = TestClient(
            create_app(settings),
            headers={"Authorization": "Bearer p2-ai-test-token"},
        )
        cls.client.__enter__()

    @classmethod
    def tearDownClass(cls) -> None:
        cls.client.__exit__(None, None, None)

    def test_caps_actions_and_stub_version(self) -> None:
        response = self.client.post(
            "/v1/diagnose",
            json={
                "requestId": "p2-caps",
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
        self.assertEqual(body["mechanism"]["mode"], "STUB")
        self.assertTrue(body["mechanism"]["mock"])
        self.assertEqual(body["mechanism"]["modelVersion"], "rules-stub-v1")
        self.assertEqual(body["source"], "RULES")
        self.assertIn("AI 生成失败", body["degradedReason"])
        # U-02: user-facing prose must not leak engineering/phase jargon;
        # the truthful stub/version labels stay in the structured mechanism.
        for jargon in ("stub", "mock", "规则桩"):
            self.assertNotIn(jargon, body["analysis"].lower())

    def test_no_citation_marks_general_advice(self) -> None:
        from app.config import Settings
        from app.rag import KnowledgeBase
        from app.router import AIService
        from app.schemas import DiagnosisRequest

        service = AIService(
            settings=Settings.from_env({}),
            knowledge_base=KnowledgeBase(),
        )
        response = asyncio.run(
            service.diagnose(
                DiagnosisRequest(
                    requestId="p2-general",
                    equipmentName="无匹配设备",
                    condition="30HZ",
                    mechanism={
                        "mode": "MODEL",
                        "modelVersion": "mech-p2-v1",
                        "condition": "30HZ",
                        "faults": [
                            {
                                "faultCode": "ZZZ_UNKNOWN",
                                "name": "未知故障",
                                "probability": 0.90,
                            }
                        ],
                    },
                )
            )
        )
        self.assertEqual(response.citations, [])
        self.assertEqual(response.citationMode, "GENERAL")
        self.assertIn("通用建议", response.analysis)

    def test_all_required_safety_notices(self) -> None:
        from app.safety import SafetyGuard

        notice = SafetyGuard().safety_notice("停送电 拆解 高空 受限空间")
        for marker in ("停送电", "拆解", "高空", "受限空间", "能量隔离"):
            self.assertIn(marker, notice)


@unittest.skipUnless(DEPS, "FastAPI/httpx/pydantic not installed")
class AI03P2ContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        from fastapi.testclient import TestClient

        from app.config import Settings
        from app.main import create_app

        settings = Settings.from_env(
            {
                "PDM_AI_ENABLE_V1": "true",
                "PDM_AI_API_TOKEN": "p2-ai-test-token",
            }
        )
        cls.client = TestClient(
            create_app(settings),
            headers={"Authorization": "Bearer p2-ai-test-token"},
        )
        cls.client.__enter__()

    @classmethod
    def tearDownClass(cls) -> None:
        cls.client.__exit__(None, None, None)

    def test_answer_has_citations_and_web_is_disabled(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={
                "requestId": "p2-qa",
                "question": "轴承振动升高如何复测？",
                "knowledgeBaseIds": ["rotating-equipment"],
            },
        )
        self.assertEqual(response.status_code, 200)
        body = response.json()
        self.assertEqual(body["contract"], "AI-03")
        self.assertFalse(body["webEnabled"])
        self.assertEqual(body["webStatus"], "DISABLED")
        self.assertTrue(body["citations"])
        source_id = body["citations"][0]["sourceId"]
        self.assertTrue(source_id)
        self.assertIn(source_id, body["answer"])
        self.assertEqual(body["citationMode"], "KB")

    def test_web_enabled_is_rejected(self) -> None:
        response = self.client.post(
            "/v1/qa",
            json={"question": "轴承振动", "webEnabled": True},
        )
        self.assertEqual(response.status_code, 400)
        self.assertEqual(response.json()["code"], "WEB_DISABLED")


class CitationBoundaryTest(unittest.TestCase):
    def test_chinese_adjacent_invented_citation_is_detected(self) -> None:
        from app.router import _invalid_citation_ids
        from app.schemas import Citation

        allowed = [Citation(sourceId="KB-ROT-001", title="旋转设备")]
        self.assertEqual(
            _invalid_citation_ids("依据KB-P1-001处理", allowed),
            ["KB-P1-001"],
        )
        self.assertEqual(
            _invalid_citation_ids("依据KB-ROT-001处理", allowed),
            [],
        )


class BoundedKnowledgeLoadTest(unittest.TestCase):
    def test_load_directory_stops_at_document_and_byte_limits(self) -> None:
        from app.rag import load_directory

        with TemporaryDirectory() as directory:
            root = Path(directory)
            for index in range(3):
                (root / f"doc-{index}.md").write_text(
                    f"# 文档 {index}\n\n轴承振动检查内容 {index}。",
                    encoding="utf-8",
                )
            self.assertEqual(len(load_directory(root, max_documents=2)), 2)
            self.assertEqual(len(load_directory(root, max_total_bytes=1)), 0)
            self.assertEqual(len(load_directory(root, max_document_bytes=2)), 0)

    def test_seeded_corpus_is_bounded_and_complete(self) -> None:
        from app.rag import default_knowledge_base, load_directory

        docs = load_directory(
            Path(__file__).resolve().parent.parent / "knowledge",
            max_documents=100,
            max_total_bytes=8_000_000,
        )
        self.assertGreaterEqual(len(docs), 6)
        self.assertGreaterEqual(default_knowledge_base().stats()["documents"], 6)


if __name__ == "__main__":
    unittest.main()
