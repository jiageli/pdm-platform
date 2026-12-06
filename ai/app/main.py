"""PDM AI service entrypoint.

``GET /health`` keeps the exact P0-A contract (four fields, no capabilities or
secrets).  P0-B ships **only** that endpoint: the AI-02/AI-03 ``/v1`` routes
are P1 work and stay unmounted unless ``PDM_AI_ENABLE_V1=true`` **and** a
non-empty ``PDM_AI_API_TOKEN`` are provided.  When enabled, every ``/v1``
request requires ``Authorization: Bearer <token>`` and a bounded body size;
enabling the flag without a token fails closed at startup.

FastAPI, pydantic and httpx are imported lazily inside :func:`create_app`, so
importing this module or running the stdlib-only test subset never requires
third-party packages.  ``uvicorn app.main:app`` still works through the
module-level ``__getattr__``.
"""

from __future__ import annotations

import hmac
import logging
from typing import Any

from .config import Settings

#: Fields guaranteed by the P0-A health contract.
HEALTH_FIELDS = ("status", "service", "phase", "model_configured")

#: Route roots that belong to the opt-in P1 surface.  P0-B never mounts them,
#: so these paths answer 404 by default.
V1_PATH_PREFIXES = ("/v1", "/api/v1/ai", "/ai", "/diagnose", "/qa")


def is_v1_path(path: str) -> bool:
    """Return True when *path* belongs to the opt-in AI-02/AI-03 surface."""
    for prefix in V1_PATH_PREFIXES:
        if path == prefix or path.startswith(prefix + "/"):
            return True
    return False


def bearer_token(authorization: str) -> str:
    """Extract a bearer token without trusting case or whitespace."""
    scheme, _, token = (authorization or "").strip().partition(" ")
    if scheme.lower() != "bearer":
        return ""
    return token.strip()


def token_matches(presented: str, expected: str) -> bool:
    """Constant-time comparison; an empty expected token never matches."""
    if not presented or not expected:
        return False
    return hmac.compare_digest(
        presented.encode("utf-8"), expected.encode("utf-8")
    )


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
    from .schemas import APIError

    resolved = settings or Settings.from_env()
    if resolved.enable_v1 and not resolved.api_token:
        # Fail closed: never expose the unauthenticated P1 routes by
        # accidentally setting only the enable flag.
        raise RuntimeError(
            "PDM_AI_ENABLE_V1 requires a non-empty PDM_AI_API_TOKEN"
        )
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
        version="0.4.0-p2",
        description=(
            "P0-B surface: GET /health only. P1 AI-02/AI-03 routes are opt-in "
            "via PDM_AI_ENABLE_V1 and protected by a bearer token. P1 adds "
            "truthful OK/DEGRADED/FAILED/BLOCKED/NO_HIT/NO_MECHANISM status, "
            "citation whitelist, mockScenario fixtures and a 12 s LLM budget. "
            "P2 adds the PDM_MODEL_MODE alias and truthful mock/remote labels; "
            "FR-22 heartbeat/circuit/compensation stay in the backend."
        ),
        lifespan=lifespan,
    )
    app.state.settings = resolved
    app.state.ai_service = service
    if resolved.enable_v1:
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

        def finish(response: Any) -> Any:
            current_id = (
                getattr(request.state, "request_id", request_id) or request_id
            )
            response.headers["X-Request-ID"] = current_id
            service.guard.log(
                service._logger,
                "ai_request",
                requestId=current_id,
                method=request.method,
                path=request.url.path,
                status=response.status_code,
                durationMs=int((time.perf_counter() - started) * 1000),
            )
            return response

        if resolved.enable_v1 and is_v1_path(request.url.path):
            length = request.headers.get("content-length")
            if length is not None:
                try:
                    declared = int(length)
                except ValueError:
                    declared = resolved.max_body_bytes + 1
                if declared > resolved.max_body_bytes:
                    return finish(
                        JSONResponse(
                            status_code=413,
                            content={
                                "code": "PAYLOAD_TOO_LARGE",
                                "message": "请求体超过上限",
                                "requestId": request_id,
                            },
                        )
                    )
            presented = bearer_token(
                request.headers.get("authorization", "")
            )
            if not token_matches(presented, resolved.api_token):
                return finish(
                    JSONResponse(
                        status_code=401,
                        headers={"WWW-Authenticate": "Bearer"},
                        content={
                            "code": "UNAUTHORIZED",
                            "message": "缺少或无效的 AI 访问令牌",
                            "requestId": request_id,
                        },
                    )
                )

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
        return finish(response)

    @app.exception_handler(APIError)
    async def business_error(
        request: Request, exc: APIError
    ) -> JSONResponse:
        request_id = getattr(request.state, "request_id", "") or ""
        return JSONResponse(
            status_code=exc.status_code,
            content={
                "code": exc.code,
                "message": exc.message,
                "requestId": request_id,
            },
        )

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
