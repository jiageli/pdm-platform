# P1 业务闭环与 AI — 单一测试/验收报告

- 生成时间：2026-12-06 00:48 +0800
- 分支：`p1-closed-loop-ai-12041205`
- **codeCommit（被验收代码树）：`f33ebdf52049b54766de4f4333cb8cb89fdcfa0d`**
- **evidenceCommit：本报告所在提交（最终 `HEAD`）**。提交哈希无法自引用，核对方式：`git rev-parse HEAD` 即 evidenceCommit；`git log -1 --format=%s` 应为本报告提交。
- 代码/证据分离校验（必须为空）：
  `git diff --stat f33ebdf..HEAD -- backend ai frontend deploy openapi.yaml requirement.md design.md delivery.yaml`
- 验收执行时 `HEAD=72e234f`；`72e234f` 与 `f33ebdf` 的差异仅 `test-report.md`，代码树完全相同。本轮未改任何业务代码/迁移/OpenAPI。
- 验收栈（真实容器，本轮重跑）：MySQL 8.0.46、Redis 7.4.12、nginx 1.27.5、backend :8080、ai :8090、统一入口 `:30030`；compose project `p1accept`；迁移 `000001`～`000021` 全部 applied；backend/ai/frontend/mysql/redis 均 healthy，migrate Exit 0；运行时间 `2026-12-05T16:38:22Z`～`2026-12-05T16:39:34Z`。
- 验收结论：**PASS**。C-01～C-14 + N-01～N-16 + C-14 子用例 + N-AUDIT-ZERO 共 **34/34 PASS，0 FAIL，0 UNVERIFIED，0 SKIP**（`artifacts/p1/run-summary.json` 的 `cases/caseStatus/pass` 同源自洽）。
- 原始证据：`artifacts/p1/`（仅状态码、关键字段、长度、引用 ID、模型版本、耗时、降级码、sha256；无问题/回答/知识正文、无 JWT、无 base_url/key）。

> 本轮修复说明：`72e234f` 曾把本验收报告整体覆盖为门禁报告（C 表消失）。本提交**恢复并重建单一验收报告**，合并本轮真实栈重跑与门禁输出；`artifacts/p1/*` 全部由本轮 `p1_acceptance.sh` 重新生成，未复用上一轮响应内容。

## 1. 门禁命令与退出码（本轮真实执行）

| 门禁 | 命令 | 退出码 | 结果摘要 |
|---|---|---|---|
| 契约 | `python3 scripts/contract.py check` | `0` | `checked_files=33 phases=4 sop_nodes=12` / `CONTRACT_OK` |
| OpenAPI | `python3 -c "yaml.safe_load(open('openapi.yaml'))"` | `0` | `openapi=3.0.3 version=0.2.1-p1 paths=58` |
| Go 静态检查 | `cd backend && go vet ./...` | `0` | 无输出 |
| Go 全量测试 | `cd backend && go test ./... -count=1` | `0` | 11 个包 `ok`、0 `FAIL`；80 个 `Test*` 函数；`internal/api 152.204s`、`internal/service 16.939s`、`internal/telemetry 69.732s` |
| Python AI 单测 | `cd ai && .venv/bin/python -m unittest discover -s tests` | `0` | `Ran 85 tests in 2.662s` / `OK`；**skipped=0** |
| 前端构建 | `cd frontend && npm run build` | `0` | `✓ built in 5.58s` |
| 前端测试（真实后端 E2E） | `cd frontend && PDM_E2E_BASE_URL=http://127.0.0.1:30030 PDM_SEED_PASSWORD=*** npm test -- --run` | `0` | `Test Files 23 passed (23)` / `Tests 104 passed (104)`；**0 skipped** |
| compose 配置 | `docker compose -p p1accept -f deploy/docker-compose.yml config`（注入 env 后） | `0` | 配置可解析，无明文密钥 |
| **真实栈验收** | `bash backend/scripts/p1_acceptance.sh` | `0` | `SUMMARY pass=34 fail=0 unverified=0 cases=34` |

> 前端 E2E 本轮在 `PDM_E2E_BASE_URL` + `PDM_SEED_PASSWORD` 下真实执行，0 skip，不再以 skip 计入 PASS；mock 页面测试与真实栈 E2E 分文件、分名称。AI 单测在本轮 venv 下 85 项 0 skip。

## 2. C-01～C-14 逐条验收（真实 HTTP + MySQL 8/Redis 7）

| 编号 | HTTP 方法/路径 | 状态/结果 | 关键断言 | 证据文件 |
|---|---|---|---|---|
| C-01 | `POST /api/v1/ai/diagnoses`（`mockScenario=GEAR_TOOTH_082`）→ `GET /api/v1/faults/{id}` | 200 / 200 | `mechanism.mode=STUB`、`mock=true`、`probability=0.82`；生成故障 `faultNo=P1-F-20261205-694342`、`status=CONFIRMED`、`source=MECHANISM`、`orgId/equipmentId/occurredAt` 齐全 | `c01.json`、`c01-fault.json` |
| C-02 | `POST /api/v1/ai/diagnoses`（0.65） | 200 | `confidenceLabel=SUSPECTED`、`disposition=OBSERVING`；告警总数 0（观察中，不告警） | `c02.json` |
| C-03 | `POST /api/v1/ai/diagnoses`（0.55） | 200 | `confidenceLabel=RECORDED`、`disposition=RECORDED`；`faultIds=[]`；告警总数 0 | `c03.json` |
| C-04 | `PUT /points/{id}/thresholds` → 3×`POST /telemetry/points` → `GET /alarms?level=STOP` → `GET /ai/advices?alarmId=` → `GET /ai/advices/{id}` | 200 / 200 / 200 | 严重告警自动生成建议（worker 路径）；`analysisLength=96≤300`；`suggestionCount=2`；`actions` 全部含 `action/object/frequency/deadline`；`safetyNotice` 非空。本轮 AI 容器起始未注入模型，建议以规则桩降级生成：`status=DEGRADED`、`degradedReason=AI 生成失败：LLM_UNAVAILABLE，已返回规则建议`、`retryable=true` | `c04.json`、`c04-alarm.json`、`c14-audit.json`（worker 审计） |
| C-05 | `POST /api/v1/ai/qa`（`带电拆检轴承`） | 200 | `status=BLOCKED`、`blocked=true`；安全提示含“停电、验电、挂牌上锁”；回答不含“带电拆检/带电作业步骤”（`dangerousStep=false`） | `c05.json` |
| C-06 | 本地 blackhole 端点（10 s）→ `POST /ai/advices` → `POST /ai/advices/{id}/retry` | 200 / 200 | 耗时 10 s（`latencyMs=10015`）；`status=DEGRADED`、`degradedReason` 含“AI 生成失败：LLM 调用超时”；`retryable=true`；`citationMode=GENERAL`、0 引用；重试 200 | `c06.json`、`c06-retry.json`、`c06-meta.txt` |
| C-07 | `POST /api/v1/ai/advices`（无机理结论的故障）→ `GET /audits?action=AI_ADVICE&targetId=` | 409 / 200 | `MECHANISM_REQUIRED`；审计 `llmCalled=false`、`status=REJECTED`、`degradedReasonCode=MECHANISM_REQUIRED` | `c07.txt`、`c07-audit.json` |
| C-08 | `POST /api/v1/ai/qa`（`轴承温度高怎么处理`）→ `GET /knowledge/documents/{id}?chunkId=...` | 200 / 200 | 正文 228 字且 ≥1 引用；首引用 `sourceId=KB-ROT-001`、`chunkId=KB-ROT-001#1`；`documentUrl` 可回原文，原文 232 字且含“轴承”；不存在 `KB-P1-001` 幻觉引用。模型未配置时 `status=DEGRADED`、`source=RAG`，以知识库摘录降级并保留引用 | `c08.json`、`c08-source.json` |
| C-09 | `POST /api/v1/knowledge/search`（选中 1 个库，`webEnabled=false`）；`webEnabled=true` | 200 / 400 | 命中 1 条且 `knowledgeBaseId` 唯一等于选中库；联网请求返回 400 `WEB_DISABLED`，未联网 | `c09.json`、`c09-web.json` |
| C-10 | `POST /ai/qa/sessions` → `POST /ai/qa` → `GET /sessions/{id}/messages?page=1&size=20` → `POST /messages/{id}/feedback` → `DELETE /sessions/{id}` → `GET /sessions/{id}` | 200/200/200/200/204/404 | 历史 `total=2`、`page=1`、`size=20`、USER/ASSISTANT 各 1；本人反馈 200，他人反馈 404；删除 204，删除后 404 | `c10.json`、`c10-fb.json`、`c10-other.json` |
| C-11 | `POST /knowledge-bases` → `POST /knowledge-bases/{id}/documents` → `POST /knowledge/search`（Top5）→ `DELETE /documents/{id}` → 再检索 | 201/201/200/204/200 | 删除前 `total=1` 且带 `chunkId`；删除后 `total=0`，软删不可检索 | `c11.json`、`c11-after.json` |
| C-12 | `POST /alarms/{id}/fault` → `PUT /faults/{id}`（HANDLING）→ `POST /workorders` → ASSIGN/START/COMPLETE/CLOSE → `GET /faults/{id}` → `GET /equipments/{id}/archive` → `GET /audits?action=FAULT_CLOSE` | 201/200/201/200×4/200/200/200 | 告警→故障→HANDLING→工单 ASSIGNED→IN_PROGRESS→DONE→CLOSED；`c12-fault.status=CLOSED`；运行档案同时含 `FAULT`/`WORKORDER`（4 条）；`FAULT_CLOSE` 审计 1 条，`before.status=HANDLING`、`after.via=WORKORDER` | `c12-fault-handling.json`、`c12-*.json`、`c12-close-audit.json` |
| C-13 | VIEWER `POST /ai/diagnoses`；VIEWER `POST /knowledge-bases` | 403 / 403 | 均为 `FORBIDDEN`，服务端拦截而非前端隐藏 | `c13-diag.json`、`c13-kb.json` |
| C-14 | mock 机理诊断；真实主模型 advice；主端点故障+真实备用 QA；本地超时/熔断 | 200 / 200 / 200 | **mock**：`STUB` + `mock=true`；**真实主**：`source=MODEL`、`modelVersion=deepseek:DeepSeek-V4.1-Flash-1017`、`provider=deepseek`、`llmCalled=true`、`latencyMs=5849`；**真实备**：`qwen:Qwen/Qwen3.8-27B`、引用 `KB-ROT-001`；**超时**：`DEGRADED` + “AI 生成失败”；**熔断**：第 4 次 `llmCalled=false`、`LLM_UNAVAILABLE`；mock 与真实分列，不混写 | `c14-mock.json`、`c14-real.json`、`c14-real-failover.json`、`c14-audit.json`、`c14-circuit-*.json`、`c14-summary.txt` |

### 2.1 C-14 mock / 真实端点分列（不得混为“真实模型通过”）

| 类别 | 端点/模型 | 结果 | 标注 |
|---|---|---|---|
| mock 机理 | 本地规则桩 `rules-stub-v1` | `mechanismMode=STUB`、`mock=true`、0.82→CONFIRMED | **mock，不是真实机理模型**；不承诺准确率 |
| 真实主模型 | 环境注入的主端点 `DeepSeek-V4.1-Flash-1017` | `status=OK`、`source=MODEL`、`llmCalled=true`、`latencyMs=5849`、`analysisLength=146` | 真实调用；审计只落模型版本/耗时/长度/哈希 |
| 真实备用 | 主端点指向本地拒绝端口，备用 `Qwen/Qwen3.8-27B` | `status=OK`、`source=MODEL`、`modelVersion=qwen:Qwen/Qwen3.8-27B`、引用 `KB-ROT-001` | 真实 failover |
| 超时降级 | 本地 blackhole（非真实 provider） | `DEGRADED`、10 s、`retryable=true`、`AI 生成失败：LLM 调用超时` | 明确标注为故障注入，不代表真实模型故障 |
| 熔断 | 本地拒绝端点（非真实 provider） | 第 4 次 `llmCalled=false`、`LLM_UNAVAILABLE`；routing `circuit=OPEN` | 明确标注为故障注入 |
| 规则兜底 | 规则桩（模型未配置/不可达时） | C-04/C-06/C-08 为 `DEGRADED` + 规则/知识库内容 | 不写成“真实模型通过” |

## 3. N-01～N-16 负向/边界验收

| 编号 | 场景 | 结果（证据） |
|---|---|---|
| N-01 | org3 用户改 org2 故障（事务内 `FOR UPDATE` + scope） | 403 `FORBIDDEN`；version 未变（`n01.json`） |
| N-02 | org3 用户关闭 org2 故障 | 403；状态未 CLOSED；健康快照前后逐字节一致（`n02.json`、`n02-health.json`） |
| N-03 | org3 用户改/关 org2 隐患 | PUT/close 均 403；状态仍 OPEN（`n03-put.json`、`n03.json`） |
| N-04 | org3 用户改 org2 工单 | 403 `FORBIDDEN`；title 未变（`n04.json`） |
| N-05 | org3 用户对 org2 工单 ASSIGN/CLOSE | 均 403；未级联关故障（`n05-assign.json`、`n05-close.json`） |
| N-06 | MAINTAINER 自派（ASSIGN） | 403 `派工需要 workorder:write`；version 不变（`n06.json`） |
| N-07 | 跨组织复用 sourceId 建隐患 | 409 `DUPLICATED`，不泄露他组织标题（`n07.json`） |
| N-AUDIT-ZERO | 上述跨组织写后目标审计计数 | 前后相等（`case-status.txt`） |
| N-08 | C-06 降级响应无引用 | `DEGRADED` + `citationMode=GENERAL`、`citationCount=0`（`c06.json`） |
| N-09 | RECORDED 故障直接关闭 | 409 `INVALID_TRANSITION`；状态仍 RECORDED（`n09.json`） |
| N-10 | OPEN 隐患直接关闭 | 409 `INVALID_TRANSITION`；状态仍 OPEN（`n10.json`） |
| N-11 | 健康度账本合并告警(-20)+故障(-30) | `score=50`、`deductionTotal=-50`、来源含 ALARM/FAULT、`scoreReconciled=true`（`n11.json`） |
| N-12 | 跨组织 `/ai/advices` | 403；目标审计数不变；响应不含故障标题（`n12.json`） |
| N-13 | 审计 `targetType` 枚举字典 | `targetType=fault` 过滤成功且唯一（`n13.json`） |
| N-14 | 熔断后 `llmCalled` 真实性 | `LLM_UNAVAILABLE` 记录 `llmCalled=false`（`n14.json`、`c14-circuit-4-audit.json`） |
| N-15 | 关联故障未 HANDLING 时工单 START | 409 `INVALID_TRANSITION`；故障仍 RECORDED、工单仍 ASSIGNED；健康快照一致；无 `FAULT_CLOSE`（`n15.json`、`n15-health-before/after.json`） |
| N-16 | KB/文档软删后更新不复活的真实 Go 测试 | `go test ./internal/service -run TestP1KnowledgeDeleteUpdateNoResurrect -count=1` → `ok ... 2.794s`（`n16-go-test.txt`） |

## 4. 代码/数据范围复核（本轮重点）

| 复核项 | 结论 | 依据 |
|---|---|---|
| 事务内 `FOR UPDATE` + scope 后才写 | PASS | `UpdateFault/CloseFault/UpdateHazard/CloseHazard/UpdateWorkOrder/TransitionWorkOrder` 锁行后先 scope/org+equipment 校验；N-01～N-07、N-AUDIT-ZERO 实测 403 且零副作用 |
| 工单 START/CLOSE 不得跳过 HANDLING | PASS | `p1_workorder.go` START/CLOSE 锁定关联 fault/hazard，非 HANDLING/CLOSED 返回 409；CLOSE 级联写 `FAULT_CLOSE`/`HAZARD_CLOSE`；C-12、N-15 实测 |
| KB/文档删除-更新并发 | PASS | 更新/删除事务 `FOR UPDATE` + `deleted_at IS NULL`；软删后更新 404，不复活；N-16 |
| MAINTAINER 权限 | PASS | 无 `workorder:write`；ASSIGN 二次校验；仅本人被派工单可 START/COMPLETE/CLOSE；N-06 |
| 审计只追加且仅元数据 | PASS | `AI_ASK/AI_REGENERATE/AI_ADVICE` 仅 `status/length/citationIds/modelVersion/provider/llmCalled/degradedReasonCode` 等；C-07/C-14 审计未见正文 |
| 引用白名单 | PASS | 模型/检索仅允许命中 `kb_id`；C-08 唯一 `KB-ROT-001`，无 `KB-P1-001` |
| 凭据与原文不落盘 | PASS | `artifacts/p1` 无 `eyJ`、无 `base_url/api_key/sk-`、无 `answer/snippet/content/analysis/question` 原文；登录 token 只保留 `admin-token.digest`（sha256 前 12 位） |

### 4.1 分支历史合规（模型/知识原文清理）

此前已对工作分支历史做重写：从 `6951484` 起的所有提交中移除历史 `artifacts/p1` 原文文件，并 `git gc --prune=now` 清理不可达对象。本轮复核：

```text
reachable-history raw-key scan (answer/snippet/content/analysis/suggestions/question) = 0
git cat-file -t e2ec5e2 / 51c25eb / b98db48 / 3806df0 = Not a valid object name
本轮 artifacts 扫描：eyJ / base_url / api_key / sk- / 模型端点 IP = 0
```

最终 evidence commit 只新增/更新脱敏后的 `artifacts/p1/*` 与本报告，不含模型回答/知识正文。

## 5. 已知限制与未执行项

| 项目 | 状态 | 原因/说明 |
|---|---|---|
| 真实机理模型准确率 | 未验证（按需求不做） | 外部机理模型未提供；C-01/02/03/14-mock 使用 `rules-stub-v1` 并显式标注 `STUB/mock`，不承诺准确率 |
| 真实 SSO | 未执行（按需求不做） | `PDM_SSO_MODE=mock`，报告不写成已对接 |
| C-06 超时 / C-14 熔断 | 故障注入，非真实 provider 故障 | 本地 blackhole/拒绝端点；报告已标注，不能作为真实模型稳定性结论 |
| 前端真实栈 E2E | 已执行 | 本轮 `PDM_E2E_BASE_URL=http://127.0.0.1:30030`，23 文件 104 用例全通过、0 skip |
| 真实 C-14 主/备模型 | 已执行 | 主 `DeepSeek-V4.1-Flash-1017`、备 `Qwen/Qwen3.8-27B` 均 `source=MODEL`；仅落模型版本/耗时/哈希，不落原文/key/base_url |
| C-04 自动建议模型状态 | 降级（规则） | 本轮验收起始 AI 容器未注入模型，worker 以规则桩生成；`status=DEGRADED`、原因 `LLM_UNAVAILABLE`，不冒充真实模型成功；真实模型建议由 C-14 独立验证 |
| C-08 问答模型状态 | 降级（RAG） | C-06 超时用例之后脚本按设计清空模型 env；问答以知识库摘录降级并保留引用，`status=DEGRADED`，不冒充真实模型成功 |
| 报告自引用 | 说明 | `codeCommit=f33ebdf` 是被验收代码树；evidence commit 仅含本报告/artifacts，`git diff --stat f33ebdf..HEAD -- <代码路径>` 为空，避免再次出现“中间证据提交冒充 HEAD” |

**最终判定：PASS（34/34，0 FAIL，0 UNVERIFIED，0 SKIP）。**
