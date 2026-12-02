"""PDM AI 服务骨架。

注意：本文件在 CI 里只做语法校验（`python3 -m py_compile`），
因此**不在模块顶层 import fastapi**，避免离线环境缺依赖时 CI 失败。
"""

from __future__ import annotations

import os
from typing import Any


def health_payload() -> dict[str, Any]:
    return {
        "status": "UP",
        "service": "pdm-ai",
        "phase": "P0-A",
        "model_configured": bool(os.environ.get("PDM_LLM_API_KEY")),
    }


def build_app() -> Any:
    """在真正运行（已安装 fastapi）时构建 ASGI 应用。"""
    from fastapi import FastAPI

    app = FastAPI(title="PDM AI Service")

    @app.get("/health")
    def health() -> dict[str, Any]:
        return health_payload()

    return app


try:  # pragma: no cover - 仅在装好依赖时生效
    app = build_app()
except Exception:  # noqa: BLE001 - 缺依赖时保持模块可导入
    app = None
