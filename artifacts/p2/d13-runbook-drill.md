executor: release-verifier-subagent

# P2 D-13 Runbook Drill

- Drill start (UTC): 2026-12-06T12:59:39Z
- Drill end (UTC): 2026-12-06T13:01:18Z
- Branch: p2-integration-release-07181200
- Commit: 4b6805366e0b3aef598202ed4a88f960f4315701
- Environment: already-running PDM stack, http://127.0.0.1:30022

| step | command | start (UTC) | end (UTC) | exit code | result |
|---|---|---|---|---|---|
| 1 | `docker compose -f deploy/docker-compose.yml ps` | 2026-12-06T12:59:39Z | 2026-12-06T12:59:39Z | 0 | All long-running services `Up (healthy)`: pdm-ai, pdm-backend, pdm-frontend, pdm-mysql, pdm-redis; pdm-migrate `Exit 0` as expected. |
| 2 | `curl -fsS http://127.0.0.1:30022/api/v1/health` | 2026-12-06T12:59:44Z | 2026-12-06T12:59:44Z | 0 | HTTP 200, `"status":"UP"`; components db UP, redis UP, timeseries UP. |
| 3 | `bash scripts/backup.sh --out artifacts/p2/backup` | 2026-12-06T12:59:46Z | 2026-12-06T12:59:47Z | 0 | Output contains `backup: checksum=OK`; dump `pdm-20261206T125946Z.sql.gz`, sha256 `be944dafe036767c32f8a9d0c11356670548d5e1c6659acaedc9e3e1cf3ef547`. |
| 4 | `F=$(ls -t artifacts/p2/backup/pdm-*.sql.gz \| head -1); bash scripts/restore.sh --dump "$F" --target "pdm_restore_d13_$(date +%s)"` | 2026-12-06T12:59:51Z | 2026-12-06T12:59:56Z | 0 | Selected newest dump `pdm-20261206T125946Z.sql.gz`; target `pdm_restore_d13_1796561991`; all table row counts matched; `rowcounts_match=yes health=UP target_dropped=yes`. |
| 5 | `TAG=$(jq -r .tag artifacts/p2/deploy-state.json); PDM_IMAGE_TAG="$TAG" docker compose -f deploy/docker-compose.yml up -d --no-build` then health check | 2026-12-06T13:00:11Z | 2026-12-06T13:00:33Z | 0 | Redeployed tag `p2-20261206125406`; compose reported up-to-date/recreated successfully; running image IDs unchanged (backend `sha256:380ef6b65c55...`, frontend `sha256:1d5c513cb6e0...`, ai `sha256:f4d98dc6387b...`); health HTTP 200 `"status":"UP"` at 2026-12-06T13:00:33Z; pdm-migrate re-ran and reached `Exit 0`. |
| 6 | `docker compose -f deploy/docker-compose.yml stop frontend`; `docker compose -f deploy/docker-compose.yml start frontend`; poll health until 200 (max 60s) | 2026-12-06T13:00:43Z | 2026-12-06T13:01:18Z | 0 | stop exit 0 (13:00:43Z-13:00:44Z); start exit 0 at 13:00:47Z; health HTTP 200 at 13:00:51Z; pdm-frontend reached `Up (healthy)` at 2026-12-06T13:01:18Z (within 60s). |
| 7 | `jq -r '.tag, .imageDigest' artifacts/p2/deploy-state.json` | 2026-12-06T13:01:18Z | 2026-12-06T13:01:18Z | 0 | Deploy state read successfully; tag `p2-20261206125406`; imageDigest `sha256:380ef6b65c55ccb63287b9b039b40fab659b3438a75a6e24b8dbbac294f946cc`. |

## Release identity

imageDigest: sha256:380ef6b65c55ccb63287b9b039b40fab659b3438a75a6e24b8dbbac294f946cc
tag: p2-20261206125406

## Notes

- No application code was modified during this drill.
- Backup and restore scripts wrote their normal evidence under `artifacts/p2/backup/` and `artifacts/p2/restore-*.log`.
- Deployed image digest was confirmed unchanged before and after the redeploy by inspecting the running containers.

PASS
