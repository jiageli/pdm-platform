"""P0-A AI service configuration.

P0-A only exposes ``GET /health``.  The three ``PDM_LLM_*`` variables are
kept as placeholders for P1; they may all be empty and the service still
starts.  Secrets are read from the environment only, never written to the
repository, logs or responses.
"""

from __future__ import annotations

import os
from dataclasses import dataclass, field
from typing import Mapping


def _env(env: Mapping[str, str], name: str, default: str = "") -> str:
    value = env.get(name)
    if value is None:
        return default
    return str(value).strip()


@dataclass(frozen=True)
class Settings:
    """Minimal P0-A settings.

    ``model_configured`` is true only when base URL, API key and model are
    all present.  A partially filled configuration is reported as false and
    never causes a startup failure.
    """

    service_name: str = "pdm-ai"
    phase: str = "P0-A"
    # The whole LLM group is excluded from repr: a stray ``repr(settings)``
    # in a log line must never disclose the endpoint, credential or model.
    llm_base_url: str = field(default="", repr=False)
    llm_api_key: str = field(default="", repr=False)
    llm_model: str = field(default="", repr=False)

    @property
    def model_configured(self) -> bool:
        return bool(self.llm_base_url and self.llm_api_key and self.llm_model)

    @classmethod
    def from_env(cls, env: Mapping[str, str] | None = None) -> "Settings":
        source: Mapping[str, str] = os.environ if env is None else env
        return cls(
            service_name=_env(source, "PDM_AI_SERVICE_NAME", "pdm-ai")
            or "pdm-ai",
            phase="P0-A",
            llm_base_url=_env(source, "PDM_LLM_BASE_URL"),
            llm_api_key=_env(source, "PDM_LLM_API_KEY"),
            llm_model=_env(source, "PDM_LLM_MODEL"),
        )

    def public_dict(self) -> dict[str, object]:
        """Safe projection; deliberately excludes base URL, key and model."""
        return {
            "service": self.service_name,
            "phase": self.phase,
            "model_configured": self.model_configured,
        }
