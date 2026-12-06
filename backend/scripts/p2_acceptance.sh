#!/usr/bin/env bash
# P2 acceptance driver. Usage: bash backend/scripts/p2_acceptance.sh d01
# Requires PDM_BASE_URL, PDM_PLATFORM_TOKEN, PDM_PLATFORM_SIGNING_SECRET,
# PDM_PLATFORM_STREAM_TOKEN, PDM_SEED_PASSWORD and (for DB assertions)
# PDM_DB_ROOT_PASSWORD + a MySQL container named by PDM_MYSQL_CONTAINER.
set -eu
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
export PDM_REPO_ROOT="${PDM_REPO_ROOT:-$ROOT}"
exec python3 "$ROOT/backend/scripts/p2_acceptance.py" "$@"
