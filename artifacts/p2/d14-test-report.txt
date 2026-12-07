# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：2026-12-07T05:21:01Z
- 分支：p2-platform-integration-release-01010000
- 代码提交（codeCommit）：f808e44854e0e95b309c11ce908dec9be2700141
- 生成时 HEAD：f808e44854e0e95b309c11ce908dec9be2700141（证据提交只追加本报告/证据，代码内容等于 codeCommit）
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
| D-08 | `PDM_DB_ROOT_PASSWORD=$PDM_DB_ROOT_PASSWORD bash scripts/backup.sh --out artifacts/p2/backup` | 0 | `d08-backup.txt` | PASS（telemetry_raw=0：快照早于 loadtest，3.6M 行大表备份路径未验证） |
| D-09 | `bash scripts/restore.sh --dump artifacts/p2/backup/pdm-*.sql.gz --target pdm_restore_<ts>` | 0 | `d09-restore.txt` | PASS（telemetry_raw=0：快照早于 loadtest，3.6M 行大表恢复路径未验证） |
| D-10 | `PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<ts>` | 0 | `d10-deploy.txt` | PASS |
| D-11 | `bash scripts/deploy.sh --inject-health-fail` | 0 | `d11-rollback.log` | PASS |
| D-12 | `bash scripts/security-scan.sh; PDM_SCAN_NEGATIVE=1 bash scripts/security-scan.sh` | 0 | `d12-security-scan.json` | PASS |
| D-13 | `bash backend/scripts/p2_acceptance.sh d13` | 0 | `d13-runbook-drill.md` | PASS |
| D-14 | `bash scripts/test-report.sh` | - | `test-report.md` | GATE（由 SOP 门禁按 artifacts 判定） |
| D-15 | `bash backend/scripts/p2_acceptance.sh d15` | 0 | `d15.json` | PASS |


## D-12 扫描明细（d12-security-scan.json）

| scanner | exitCode | scanComplete | highFindings | summary |
|---|---|---|---|---|
| govulncheck | 0 | true | 0 | No reachable vulnerabilities found (function-level=0, advisories=7, ids=GO-2026-4762,GO-2026-5471,GO-2026-6061,GO-2026-6348,GO-2026-6441,GO-2026-6443,GO-2026-6695) |
| npm-audit | 0 | true | 0 | high=0 critical=0 total=0 exit=0 |
| pip-audit | 0 | true | 0 | scope=runtime-direct(pinned,no-deps,disable-pip,dev-excluded) packages=4 vulnerable=0 exit=0 |
| image-scan | 0 | true | 0 | scanner=trivy image=pdm-backend:p2-20261206171326 osHighCritical=0 goFindingsSkipped(govulncheck-authoritative)=0 exit=0 |
| secret-scan | 0 | true | 0 | filesScanned=3302 hits=0 |

## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-14 行由 SOP 门禁按 artifacts 自动判定；本脚本不写 D-14 的自评 PASS，也不写 `d14.exit`。
- D-12 额外要求 `d12-negative.txt`：govulncheck 加载失败、镜像扫描 exit 2（空 JSON 与合法空 Results 两种）都必须 `scanComplete=false/scanFailed=true` 且整体非 0；JSON 保留 govulncheck/npm/pip/image 各自真实 exit+summary。
- D-12 正向 JSON 来自 2026-12-06 真实栈（5 类扫描 scanComplete=true/exit=0，镜像 trivy osHighCritical=0）。本轮独立复跑 govulncheck exit=0（7 advisories/0 reachable）、npm audit exit=0、pip-audit exit=0；镜像正向扫描因本容器无 registry/trivy 未重跑，fail-closed 由 d12-negative 的 3 个负向用例证明，未写成重新扫描通过。
- D-07 额外要求独立 `d07-rowcount.txt`（SQL 与数据库计数），且 `d07-loadtest.json` 的 CPU/IO 余量均 ≥30；D-07 结果只在 live 上调资源口径成立（MySQL 8 CPU/6GiB、backend 4 CPU），默认 compose 限额不可复现，获批偏差见 delivery.yaml `approvedDeviations.d07LoadtestResources`。
- D-08/D-09 的备份快照早于 loadtest：`telemetry_raw=0`，3.6M 行大表路径未验证，不作大表恢复通过结论。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时保持 UNVERIFIED。D-11 本次 from/to 为同一 digest，只验证编排回滚。
- SSO/能源平台/模型服务均为 mock，未对接真实系统；D-06 证据显式 `mock=true/mockVersion=mock-model-v1`。D-01～D-05 历史证据生成于 mock 字段落证之前，脚本已补字段但需下次真实栈重跑才生效，不得写成已对接。

