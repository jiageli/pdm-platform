"""PDM AI service entrypoint.

``GET /health`` keeps the exact P0-A contract (four fields, no capabilities or
secrets).  AI-02/AI-03 routes are additive and P0-B does not invoke them from
the backend; they are ready for P1 integration.

FastAPI, pydantic and httpx are imported lazily inside :func:`create_app`, so
importing this module or running the stdlib-only test subset never requires
third-party packages.  ``uvicorn app.main:app`` still works through the
module-level ``__getattr__``.
"""

from __future__ import annotations

import logging
from typing import Any

from .config import Settings

#: Fields guaranteed by the P0-A health contract.
HEALTH_FIELDS = ("status", "service", "phase", "model_configured")


def health_payload(settings: Settings | None = None) -> dict[str, Any]:
    """Return the P0-A health body using only the standard library."""
    resolved = settings or Settings.from_env()
    return {
        "status": "UP",
        "service": resolved.service_name,
        "phase": resolved.phase,
        "model_configured": resolved.model_configured,
    }


def create_app(settings: Settings | None = None) -> Any:
    """Build the FastAPI application (third-party imports happen here)."""
    from contextlib import asynccontextmanager

    from fastapi import FastAPI, Request
    from fastapi.exceptions import RequestValidationError
    from fastapi.responses import JSONResponse

    from .router import AIService, build_router

    resolved = settings or Settings.from_env()
    logging.basicConfig(
        level=getattr(logging, resolved.log_level, logging.INFO),
        format="%(message)s",
    )
    service = AIService(resolved)

    @asynccontextmanager
    async def lifespan(_app: Any):
        yield
        await service.aclose()

    app = FastAPI(
        title="PDM AI Service",
        version="0.2.0",
        description=(
            "P0-A /health plus P1-ready AI-02 diagnosis and AI-03 knowledge QA. "
            "P0-B does not call these routes."
        ),
        lifespan=lifespan,
    )
    app.state.settings = resolved
    app.state.ai_service = service
    app.include_router(build_router(service))

    @app.middleware("http")
    async def request_context(request: Request, call_next: Any) -> Any:
        import time
        import uuid

        request_id = (request.headers.get("X-Request-ID") or "").strip()
        if not request_id:
            request_id = uuid.uuid4().hex
        request.state.request_id = request_id
        started = time.perf_counter()
        try:
            response = await call_next(request)
        except Exception:
            service.guard.log(
                service._logger,
                "ai_request_error",
                requestId=request_id,
                method=request.method,
                path=request.url.path,
                status=500,
                durationMs=int((time.perf_counter() - started) * 1000),
            )
            raise
        # The endpoint may adopt a body-level requestId; keep header, log and
        # response body consistent.
        request_id = getattr(request.state, "request_id", request_id) or request_id
        response.headers["X-Request-ID"] = request_id
        service.guard.log(
            service._logger,
            "ai_request",
            requestId=request_id,
            method=request.method,
            path=request.url.path,
            status=response.status_code,
            durationMs=int((time.perf_counter() - started) * 1000),
        )
        return response

    @app.exception_handler(RequestValidationError)
    async def validation_error(
        request: Request, exc: RequestValidationError
    ) -> JSONResponse:
        request_id = getattr(request.state, "request_id", "") or ""
        details = [
            {
                "loc": list(error.get("loc") or []),
                "type": str(error.get("type") or ""),
                "msg": str(error.get("msg") or ""),
            }
            for error in exc.errors()
        ]
        return JSONResponse(
            status_code=422,
            content={
                "code": "VALIDATION_ERROR",
                "message": "请求参数校验失败",
                "requestId": request_id,
                "details": details,
            },
        )

    @app.exception_handler(Exception)
    async def internal_error(request: Request, exc: Exception) -> JSONResponse:
        request_id = getattr(request.state, "request_id", "") or ""
        service.guard.log(
            service._logger,
            "ai_unhandled_error",
            requestId=request_id,
            path=request.url.path,
            errorType=type(exc).__name__,
        )
        return JSONResponse(
            status_code=500,
            content={
                "code": "INTERNAL_ERROR",
                "message": "AI 服务内部错误",
                "requestId": request_id,
            },
        )

    @app.get("/health", tags=["health"])
    def health() -> dict[str, Any]:
        return health_payload(resolved)

    return app


def __getattr__(name: str) -> Any:
    """Lazily provide ``app.main:app`` without importing FastAPI on import."""
    if name == "app":
        return create_app()
    raise AttributeError(f"module {__name__!r} has no attribute {name!r}")
