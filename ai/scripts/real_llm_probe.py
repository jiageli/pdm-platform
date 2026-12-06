#!/usr/bin/env python3
"""Optional real-LLM probe for P2 evidence.

This script is *not* part of the automated test suite: the normal gate uses
``httpx.MockTransport`` so it never depends on an external model.  When the
operator injects ``PDM_LLM_BASE_URL`` / ``PDM_LLM_API_KEY`` / ``PDM_LLM_MODEL``
(or the Qwen/DeepSeek specific aliases), it sends one tiny JSON-mode request
through the same router used by AI-02/AI-03 and prints a metadata-only result.

It never prints the endpoint, API key, prompt, or model response body; only the
status, provider/model label, attempt count, latency and response SHA-256 are
recorded.  With no key it exits 0 and reports ``realCall=false`` so evidence
cannot accidentally present a mock/unit-test result as a real call.

Usage:
    cd ai && ../.venv/bin/python scripts/real_llm_probe.py
"""

from __future__ import annotations

import asyncio
import hashlib
import json
import os
import sys
from pathlib import Path

# Allow running from ai/ or repository root without installing the package.
_AI_ROOT = Path(__file__).resolve().parent.parent
if str(_AI_ROOT) not in sys.path:
    sys.path.insert(0, str(_AI_ROOT))

from app.config import Settings  # noqa: E402
from app.llm import LLMRouter  # noqa: E402

PROMPT = (
    "Return only a JSON object with the single key ok and boolean value true."
)


def main() -> int:
    settings = Settings.from_env(os.environ)
    if not settings.llm_base_url or not settings.llm_model:
        print(
            json.dumps(
                {
                    "realCall": False,
                    "status": "SKIPPED",
                    "reason": "LLM base/model not configured",
                },
                ensure_ascii=False,
            )
        )
        return 0
    if not settings.model_configured:
        print(
            json.dumps(
                {
                    "realCall": False,
                    "status": "SKIPPED",
                    "reason": "PDM_LLM_API_KEY not injected; no unauthenticated call attempted",
                    "modelConfigured": False,
                },
                ensure_ascii=False,
            )
        )
        return 0

    router = LLMRouter(settings)

    async def run() -> int:
        result = await router.generate_json(
            [{"role": "user", "content": PROMPT}],
            temperature=0.0,
            max_tokens=32,
        )
        payload = {
            "realCall": bool(result.request_sent),
            "status": "OK" if result.ok else "FAILED",
            "provider": result.provider or None,
            "model": result.model or None,
            "attempts": result.attempts,
            "latencyMs": result.latency_ms,
            "errorCode": result.error_code or None,
            # Response text is intentionally not persisted; the hash lets the
            # report prove a non-empty response without storing model output.
            "responseSha256": (
                hashlib.sha256(result.text.encode("utf-8")).hexdigest()
                if result.text
                else None
            ),
            "responseChars": len(result.text),
        }
        print(json.dumps(payload, ensure_ascii=False))
        return 0 if result.ok else 1

    try:
        return asyncio.run(run())
    finally:
        asyncio.run(router.aclose())


if __name__ == "__main__":
    raise SystemExit(main())
