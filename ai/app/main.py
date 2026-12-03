"""PDM AI service entrypoint for P0-A.

P0-A deliberately exposes only ``GET /health``.  The diagnosis / QA / RAG
surface belongs to P1 and is not implemented here.

FastAPI is imported lazily inside :func:`create_app`, so importing this
module (or running the standard-library test suite on a clean system
Python) never requires third-party packages.  ``uvicorn app.main:app``
still works: the module-level ``__getattr__`` builds the ASGI app on first
attribute access, which happens after uvicorn has loaded FastAPI in the
container image.
"""

from __future__ import annotations

from typing import Any

from .config import Settings

#: Fields guaranteed by the P0-A health contract.
HEALTH_FIELDS = ("status", "service", "phase", "model_configured")


def health_payload(settings: Settings | None = None) -> dict[str, Any]:
    """Return the P0-A health body using only the standard library.

    The response intentionally makes no claim about diagnosis, QA or RAG
    capabilities; those are P1 concerns.
    """
    resolved = settings or Settings.from_env()
    return {
        "status": "UP",
        "service": resolved.service_name,
        "phase": resolved.phase,
        "model_configured": resolved.model_configured,
    }


def create_app(settings: Settings | None = None) -> Any:
    """Build the FastAPI application.

    Importing FastAPI happens here rather than at module import time.  The
    function is only called by uvicorn or by an explicit caller that has
    installed the runtime dependencies.
    """
    from fastapi import FastAPI

    resolved = settings or Settings.from_env()

    app = FastAPI(
        title="PDM AI Service",
        version="0.1.0",
        description="P0-A health endpoint only; diagnosis/QA/RAG are P1.",
    )
    app.state.settings = resolved

    @app.get("/health", tags=["health"])
    def health() -> dict[str, Any]:
        return health_payload(resolved)

    return app


def __getattr__(name: str) -> Any:
    """Lazily provide ``app.main:app`` without importing FastAPI on import."""
    if name == "app":
        return create_app()
    raise AttributeError(f"module {__name__!r} has no attribute {name!r}")
