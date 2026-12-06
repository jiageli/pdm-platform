# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：2026-12-06T19:56:02Z
- 分支：p2-platform-integration-release-01010000
- 提交：fa8f43e75adf7c6008a19cf8fa8df6d3dbc9dc54
- 镜像 digest：`sha256:c725b281050a9228eab8144a5dc274baaf2ee5d1d3a0d1b720dc306792e7772c`
- deploy-state tag：`p2-20261206171326`
- 证据目录：`artifacts/p2`
- 环境：PDM_ENV=unknown；MySQL：UNVERIFIED；Redis：UNVERIFIED
- 迁移：see artifacts/p2/compose-ps.txt + schema_migrations（000022～000025 为 P2 追加；历史迁移未修改）
- 结论（不含 D-14，D-14 由门禁判定）：PASS

| 项号 | 命令 | 退出码 | 证据文件 | 结论 |
|---|---|---|---|---|
| D-01 | `bash backend/scripts/p2_acceptance.sh d01` | 0 | `d01.json` | PASS |
| D-02 | `PDM_BASE_URL=http://127.0.0.1:8080 bash backend/scripts/p2_acceptance.sh d02` | 0 | `d02.json` | PASS |
| D-03 | `bash backend/scripts/p2_acceptance.sh d03` | 0 | `d03.json` | PASS |
| D-04 | `bash backend/scripts/p2_acceptance.sh d04` | 0 | `d04.json` | PASS |
| D-05 | `bash backend/scripts/p2_acceptance.sh d05` | 0 | `d05.json` | PASS |
| D-06 | `bash backend/scripts/p2_acceptance.sh d06` | 0 | `d06.json` | PASS |
| D-07 | `PDM_TELEMETRY_RATE_LIMIT=1000 bash backend/scripts/p2_loadtest.sh --devices 2000 --hz 1 --minutes 30` | 0 | `d07-loadtest.json` | PASS |
| D-08 | `PDM_DB_ROOT_PASSWORD=$PDM_DB_ROOT_PASSWORD bash scripts/backup.sh --out artifacts/p2/backup` | 0 | `d08-backup.txt` | PASS |
| D-09 | `bash scripts/restore.sh --dump artifacts/p2/backup/pdm-*.sql.gz --target pdm_restore_<ts>` | 0 | `d09-restore.txt` | PASS |
| D-10 | `PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<ts>` | 0 | `d10-deploy.txt` | PASS |
| D-11 | `bash scripts/deploy.sh --inject-health-fail` | 0 | `d11-rollback.log` | PASS |
| D-12 | `bash scripts/security-scan.sh; PDM_SCAN_NEGATIVE=1 bash scripts/security-scan.sh` | 0 | `d12-security-scan.json` | PASS |
| D-13 | `bash backend/scripts/p2_acceptance.sh d13` | 0 | `d13-runbook-drill.md` | PASS |
| D-14 | `bash scripts/test-report.sh` | - | `test-report.md` | GATE（由 SOP 门禁按 artifacts 判定） |
| D-15 | `bash backend/scripts/p2_acceptance.sh d15` | 0 | `d15.json` | PASS |


## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-14 行由 SOP 门禁按 artifacts 自动判定；本脚本不写 D-14 的自评 PASS，也不写 `d14.exit`。
- D-12 额外要求 `d12-negative.txt`（`GOVULNCHECK_BIN=/bin/false` 必须非 0），并在 JSON 中保留 govulncheck/npm/pip/image 各自 exit+summary。
- D-07 额外要求独立 `d07-rowcount.txt`（SQL 与数据库计数），且 `d07-loadtest.json` 的 CPU/IO 余量均 ≥30。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时保持 UNVERIFIED。
- mock 外部系统（SSO/平台/模型）证据均带 `mock=true`；不得写成已对接真实系统。

