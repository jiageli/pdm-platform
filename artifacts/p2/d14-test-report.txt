# PDM P2 测试门禁报告（D-01～D-15 证据矩阵）

- 生成时间：2026-12-06T09:49:21Z
- 分支：p2-integration-release-12060503
- 提交：7d54ae2
- 镜像 digest：`sha256:f784f9615bfb1e09b06970889772f432a23cd383f611efe5d0231b3f750afaf3`
- 证据目录：`artifacts/p2`
- 结论：FAIL（存在 UNVERIFIED/FAIL 项，未执行项不得写成通过）

| 项号 | 命令 | 退出码 | 证据文件 | 结论 |
|---|---|---|---|---|
| D-01 | `bash backend/scripts/p2_acceptance.sh d01` | 0 | `d01.json` | PASS |
| D-02 | `bash backend/scripts/p2_acceptance.sh d02` | 0 | `d02.json` | PASS |
| D-03 | `bash backend/scripts/p2_acceptance.sh d03` | 0 | `d03.json` | PASS |
| D-04 | `bash backend/scripts/p2_acceptance.sh d04` | 0 | `d04.json` | PASS |
| D-05 | `bash backend/scripts/p2_acceptance.sh d05` | 0 | `d05.json` | PASS |
| D-06 | `bash backend/scripts/p2_acceptance.sh d06` | 0 | `d06.json` | PASS |
| D-07 | `bash backend/scripts/p2_loadtest.sh --devices 2000 --hz 1 --minutes 30` | 0 | `d07-loadtest.json` | PASS |
| D-08 | `bash scripts/backup.sh --out artifacts/p2/backup` | 0 | `d08-backup.txt` | PASS |
| D-09 | `bash scripts/restore.sh --dump artifacts/p2/backup/pdm-*.sql.gz --target pdm_restore_<ts>` | 0 | `d09-restore.txt` | PASS |
| D-10 | `PDM_FRONTEND_PORT=30022 bash scripts/deploy.sh --tag p2-<ts>` | - | `d10-deploy.txt` | UNVERIFIED（evidence missing） |
| D-11 | `bash scripts/deploy.sh --inject-health-fail` | - | `d11-rollback.log` | UNVERIFIED（evidence missing） |
| D-12 | `bash scripts/security-scan.sh + GOVULNCHECK_BIN=/bin/false bash scripts/security-scan.sh` | 0 | `d12-security-scan.json` | PASS |
| D-13 | `bash backend/scripts/p2_acceptance.sh d13` | - | `d13-runbook-drill.md` | UNVERIFIED（evidence missing） |
| D-14 | `bash scripts/test-report.sh` | 0 | `d14-test-report.txt` | PASS |
| D-15 | `bash backend/scripts/p2_acceptance.sh d15` | 0 | `d15.json` | PASS |


## 说明

- 所有结论只认证据文件 + 退出码；缺证据或空证据一律 UNVERIFIED 并阻断。
- D-12 额外要求 `d12-negative.txt`（`GOVULNCHECK_BIN=/bin/false` 必须非 0）。
- D-07 额外要求独立 `d07-rowcount.txt`（SQL 与数据库计数），不采信生成器自报。
- D-10/D-11/D-13 必须由真实部署/非实现者执行产生；未执行时本报告保持 UNVERIFIED。
