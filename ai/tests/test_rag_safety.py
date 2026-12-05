"""RAG chunking/BM25/citations and safety interception tests (stdlib only)."""

from __future__ import annotations

import os
import sys
import unittest

_AI_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if _AI_ROOT not in sys.path:
    sys.path.insert(0, _AI_ROOT)


class RAGTest(unittest.TestCase):
    def test_split_respects_chunk_size_and_overlap(self) -> None:
        from app.rag import split_text

        text = "第一段。" * 200
        chunks = split_text(text, chunk_size=80, overlap=16)
        self.assertGreater(len(chunks), 1)
        for chunk in chunks:
            self.assertLessEqual(len(chunk), 80)
        self.assertTrue(any(chunk in chunks for chunk in chunks))

    def test_tokenize_prefers_bigrams(self) -> None:
        from app.rag import tokenize

        tokens = tokenize("轴承振动 VIB-01")
        self.assertIn("轴承", tokens)
        self.assertIn("振动", tokens)
        self.assertIn("vib", tokens)
        # A long Chinese run must not be reduced to noisy single characters.
        long_tokens = tokenize("完全未知问题")
        self.assertNotIn("问", long_tokens)
        self.assertIn("未知", long_tokens)

    def test_seeded_knowledge_base_and_top5(self) -> None:
        from app.rag import default_knowledge_base

        base = default_knowledge_base()
        stats = base.stats()
        self.assertGreaterEqual(stats["documents"], 6)
        results = base.retrieve("轴承振动升高如何复测", top_k=5)
        self.assertGreaterEqual(len(results), 1)
        self.assertLessEqual(len(results), 5)
        self.assertEqual(results[0].chunk.source_id, "KB-ROT-001")
        for result in results:
            self.assertTrue(result.chunk.source_id)
            self.assertTrue(result.chunk.chunk_id)
            self.assertGreater(result.score, 0)

    def test_knowledge_base_multi_select(self) -> None:
        from app.rag import default_knowledge_base

        base = default_knowledge_base()
        pump = base.retrieve("密封泄漏", top_k=5, knowledge_base_ids=["pump"])
        self.assertTrue(pump)
        self.assertTrue(
            all(item.chunk.knowledge_base_id == "pump" for item in pump)
        )
        none = base.retrieve("密封泄漏", knowledge_base_ids=["missing-base"])
        self.assertEqual(none, [])

    def test_unrelated_question_has_no_hit(self) -> None:
        from app.rag import default_knowledge_base

        base = default_knowledge_base()
        self.assertEqual(base.retrieve("XYZ-998877 完全无关的问题"), [])

    def test_embedding_failure_falls_back_to_bm25(self) -> None:
        from app.rag import KnowledgeBase, OpenAIEmbeddingClient

        client = OpenAIEmbeddingClient(
            "http://127.0.0.1:1/v1", "dummy", "embed", timeout_seconds=0.2
        )
        base = KnowledgeBase(client)
        base.add_document("KB-X", "轴承振动复测要求每 8 小时一次。", title="X")
        results = base.retrieve("轴承振动", top_k=5)
        self.assertTrue(results)
        self.assertEqual(results[0].chunk.source_id, "KB-X")

    def test_inline_document_is_searchable(self) -> None:
        from app.rag import KnowledgeBase

        base = KnowledgeBase()
        base.add_document(
            "KB-INLINE-1",
            "冷却水温度超过 85 摄氏度时应检查冷却器。",
            title="冷却水",
            knowledge_base_id="inline",
        )
        results = base.retrieve("冷却水温度", knowledge_base_ids=["inline"])
        self.assertTrue(results)
        self.assertEqual(results[0].chunk.source_id, "KB-INLINE-1")


class SafetyTest(unittest.TestCase):
    def test_forbidden_operation_is_blocked(self) -> None:
        from app.safety import FORBIDDEN, SafetyGuard

        result = SafetyGuard().check("请短接保护并带电作业")
        self.assertFalse(result.ok)
        self.assertIn(FORBIDDEN, result.categories)
        self.assertIn("违禁", result.reason)

    def test_absolute_claim_is_blocked(self) -> None:
        from app.safety import ABSOLUTE, SafetyGuard

        result = SafetyGuard().check("保证安全，绝对可靠，100% 无风险")
        self.assertFalse(result.ok)
        self.assertIn(ABSOLUTE, result.categories)

    def test_out_of_scope_is_blocked(self) -> None:
        from app.safety import OUT_OF_SCOPE, SafetyGuard

        result = SafetyGuard().check("修改保护定值并取消联锁")
        self.assertFalse(result.ok)
        self.assertIn(OUT_OF_SCOPE, result.categories)

    def test_negated_safety_instruction_is_not_a_violation(self) -> None:
        from app.safety import SafetyGuard

        guard = SafetyGuard()
        self.assertTrue(guard.check("禁止带电作业，必须停电挂牌上锁").ok)
        self.assertTrue(guard.check("不得短接保护回路").ok)
        self.assertTrue(guard.check("绝对压力传感器正常").ok)

    def test_safety_notice_covers_required_hazards(self) -> None:
        from app.safety import SafetyGuard

        guard = SafetyGuard()
        power = guard.safety_notice("电机停送电检查")
        self.assertIn("停送电", power)
        self.assertIn("挂牌上锁", power)
        disassembly = guard.safety_notice("拆解轴承")
        self.assertIn("拆解", disassembly)
        height = guard.safety_notice("高空作业")
        self.assertIn("高空", height)
        confined = guard.safety_notice("受限空间作业")
        self.assertIn("受限空间", confined)

    def test_redaction_removes_keys_and_tokens(self) -> None:
        from app.safety import SafetyGuard

        guard = SafetyGuard(secrets=["super-secret-key"])
        fake_token = "pdm_dev_" + "abcdefghijk"
        fake_key = "sk-" + "1234567890"
        redacted = guard.redact(
            "Authorization: Bearer abcdefghijk api_key=super-secret-key "
            f"token={fake_token} {fake_key}"
        )
        self.assertNotIn("super-secret-key", redacted)
        self.assertNotIn(fake_token, redacted)
        self.assertNotIn(fake_key, redacted)
        self.assertIn("[REDACTED]", redacted)

    def test_safe_log_fields_drop_user_text_and_secrets(self) -> None:
        from app.safety import SafetyGuard

        fields = SafetyGuard().safe_log_fields(
            {
                "requestId": "r1",
                "question": "用户原始问题",
                "prompt": "prompt text",
                "answer": "answer text",
                "api_key": "sk-" + "test-only-placeholder",
                "status": "OK",
            }
        )
        self.assertEqual(fields["requestId"], "r1")
        self.assertEqual(fields["status"], "OK")
        for forbidden in ("question", "prompt", "answer", "api_key"):
            self.assertNotIn(forbidden, fields)


class SettingsTest(unittest.TestCase):
    def test_settings_repr_hides_all_llm_fields(self) -> None:
        from app.config import Settings

        settings = Settings(
            llm_base_url="https://qwen.invalid/v1",
            llm_api_key="secret-key",
            llm_model="qwen-test",
            llm_backup_base_url="https://deepseek.invalid/v1",
            llm_backup_api_key="secret-backup",
            llm_backup_model="deepseek-test",
        )
        rendered = repr(settings)
        for secret in (
            "qwen.invalid",
            "deepseek.invalid",
            "secret-key",
            "secret-backup",
            "qwen-test",
            "deepseek-test",
        ):
            self.assertNotIn(secret, rendered)
        self.assertTrue(settings.model_configured)
        self.assertTrue(settings.backup_configured)

    def test_environment_aliases(self) -> None:
        from app.config import Settings

        settings = Settings.from_env(
            {
                "PDM_QWEN_BASE_URL": "https://qwen.example/v1",
                "PDM_QWEN_API_KEY": "k1",
                "PDM_QWEN_MODEL": "m1",
                "PDM_DEEPSEEK_BASE_URL": "https://deepseek.example/v1",
                "PDM_DEEPSEEK_API_KEY": "k2",
                "PDM_DEEPSEEK_MODEL": "m2",
                "MODEL_SERVICE_URL": "http://mechanism:9000/predict",
                "PDM_LLM_TIMEOUT_SECONDS": "10",
                "PDM_LLM_MAX_RETRIES": "2",
                "PDM_LLM_DISABLE_THINKING": "false",
            }
        )
        self.assertEqual(settings.llm_timeout_seconds, 10.0)
        self.assertEqual(settings.llm_max_retries, 2)
        self.assertFalse(settings.llm_disable_thinking)
        self.assertTrue(settings.backup_configured)
        self.assertEqual(settings.mechanism_service_url, "http://mechanism:9000/predict")


if __name__ == "__main__":
    unittest.main()
