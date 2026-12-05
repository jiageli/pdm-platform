# P1 业务闭环与 AI — 测试与真实栈验收报告

- 时间：2026-12-05 22:35 +0800
- 分支：`p1-closed-loop-ai-12041205`
- 代码与验收运行提交：`cb9e7f0`（`artifacts/p1/stack.txt.code_commit` 同值）
- 证据提交：本提交（仅新增/更新 `artifacts/p1/` 与 `test-report.md`，不改业务代码；其父提交为 `cb9e7f0`）
- 说明：提交哈希无法自引用；代码树在 `cb9e7f0` 与本次证据提交之间完全一致（`git diff --stat cb9e7f0 -- backend deploy ai frontend` 为空）。
- 栈：`docker compose -p p1accept`，MySQL **8.0.46** + Redis **7.4.12** + backend + ai + nginx **1.27.5** `:30030`；`/api/v1/health` 返回 `phase=P1`，`db/redis/timeseries=UP`；迁移 `000001`～`000021` 全部 applied。

## 1. 门禁命令与真实退出码

| 门禁 | 命令 | 结果 |
|---|---|---|
| 契约 | `python3 scripts/contract.py check` | `CONTRACT_OK`，exit **0**；`checked_files=33 phases=4 sop_nodes=12` |
| Compose 校验 | `docker compose -f deploy/docker-compose.yml config` | 233 行配置输出，exit **0** |
| 后端静态检查 | `cd backend && go vet ./...` | exit **0**（`-buildvcs=false` 规避容器 Git 环境） |
| 后端单测 | `cd backend && go test ./... -count=1` | exit **0**；packages_ok=11 packages_fail=0；**73 tests pass / 0 fail / 0 skip** |
| AI 单测（compose `ai` 容器内） | `docker compose ... exec -T ai python -m unittest discover -s tests -v` | `Ran 84 tests ... OK`，exit **0**，**skip=0** |
| 前端单测 + 真实后端 E2E | `PDM_E2E_BASE_URL=http://127.0.0.1:30030 PDM_SEED_PASSWORD=*** npm test -- --run` | `Test Files 21 passed (21)`；**98 passed / 0 skipped**，exit **0** |
| P1 验收矩阵 | `bash backend/scripts/p1_acceptance.sh`（主/备模型 key 由 PID 1 注入环境提供，未落盘） | **32 PASS / 0 FAIL / 0 UNVERIFIED**，exit **0** |

后端新增/相关测试（`go test -json` 计数）：`TestP1CloseRequiresHandling`、`TestP1HealthLedgerMergesAlarmAndFault`、`TestP1AdviceCrossOrgForbiddenNoAudit`、`TestP1AuditTargetTypeDictionary`、`TestP1RegenerateKeepsKnowledgeBaseSelection`、`TestP1PurgeExpiredQaMessagesByCursor`，以及既有 C-01～C-13 / N-01～N-08 / MAINTAINER 权限用例。

## 2. 真实栈 C-01～C-14 证据

所有响应正文只落在临时文件；`artifacts/p1/*` 仅保留状态、长度、引用 ID、provider/modelVersion、耗时和 `responseSha256`，不含 question/answer/snippet/analysis/suggestions/知识正文/prompt/base_url/API key。JWT 只落 sha256 前 12 位。

| 用例 | HTTP 方法/路径 | 状态码 | 关键字段断言 | 证据文件 | 结果 |
|---|---|---|---|---|---|
| C-01 | `POST /api/v1/ai/diagnoses`；`GET /api/v1/faults/{id}` | 200 / 200 | STUB+mock=true；概率 0.82；故障 source=MECHANISM、confidence=0.82、status=CONFIRMED、faultNo/orgId/occurredAt 齐全 | `c01.json`、`c01-fault.json` | PASS |
| C-02 | `POST /api/v1/ai/diagnoses`；`GET /api/v1/alarms?deviceId=` | 200 / 200 | confidenceLabel=SUSPECTED、disposition=OBSERVING；告警 total=0 | `c02.json` | PASS |
| C-03 | `POST /api/v1/ai/diagnoses`；`GET /api/v1/alarms?deviceId=` | 200 / 200 | confidenceLabel=RECORDED、disposition=RECORDED；告警 total=0 | `c03.json` | PASS |
| C-04 | `GET /api/v1/ai/advices/{id}`（STOP 告警 outbox 自动生成） | 200 | analysisLength≤300；suggestions≥1；actions≥1 且 action/object/frequency/deadline 全有；safetyNotice 存在 | `c04.json`、`c04-alarm.json` | PASS |
| C-05 | `POST /api/v1/ai/qa` | 200 | status=BLOCKED、blocked=true；safetyNotice 含停电/验电/挂牌上锁；answer 不含危险步骤 | `c05.json` | PASS |
| C-06 | `POST /api/v1/ai/advices`；`POST /api/v1/ai/advices/{id}/retry` | 200 / 200 | 10 s 超时→DEGRADED；“AI 生成失败”；retryable=true；citationMode=GENERAL、citationCount=0；retry 200；耗时 10 s | `c06.json`、`c06-retry.json`、`c06-meta.txt` | PASS |
| C-07 | `POST /api/v1/ai/advices`；`GET /api/v1/audits` | 409 / 200 | 409 MECHANISM_REQUIRED；审计 `llmCalled=false`；未调用 LLM | `c07.txt`、`c07-audit.json` | PASS |
| C-08 | `POST /api/v1/ai/qa`；`GET /api/v1/knowledge/documents/{id}?chunkId=...` | 200 / 200 | answerLength>0；≥1 引用；sourceId=KB-ROT-001；documentUrl 可回原文且正文含“轴承”；无 KB-P1-001 | `c08.json`、`c08-source.json` | PASS |
| C-09 | `POST /api/v1/knowledge/search`；`POST` webEnabled=true | 200 / 400 | items≥1 且 knowledgeBaseId 全部=rotating-equipment；webEnabled=true 返回 400 WEB_DISABLED | `c09.json`、`c09-web.json` | PASS |
| C-10 | `POST /ai/qa/sessions`；`POST /ai/qa`；`GET /ai/qa/sessions/{id}/messages?page=1&size=20`；`POST /ai/qa/messages/{id}/feedback`；`DELETE /ai/qa/sessions/{id}`；`GET` 同 id | 200 / 200 / 200 / 200 / 204 / 404 | total=2；page=1 最新消息；本人反馈 200；他人反馈 404；删除 204；删后 404 | `c10.json`、`c10-fb.json`、`c10-other.json` | PASS |
| C-11 | `POST /knowledge-bases`；`POST /.../documents`；`POST /knowledge/search`；`DELETE /.../documents/{id}`；再次检索 | 201 / 201 / 200 / 204 / 200 | 命中 chunkId；删除后 total=0（软删不可检索） | `c11.json`、`c11-after.json` | PASS |
| C-12 | `POST /alarms/{id}/fault`；`POST /workorders`；`POST /workorders/{id}/transitions` ×4；`GET /faults/{id}`；`GET /equipments/{id}/archive` | 201 / 201 / 200×4 / 200 / 200 | 故障 CLOSED；档案同时含 FAULT + WORKORDER（total=4） | `c12-fault.json`、`c12-archive.json`、`c12-{ASSIGN,START,COMPLETE,CLOSE}.json` | PASS |
| C-13 | `POST /ai/diagnoses`（VIEWER）；`POST /knowledge-bases`（VIEWER） | 403 / 403 | 两者均 `code=FORBIDDEN` | `c13-diag.json`、`c13-kb.json` | PASS |
| C-14 | mock：`POST /ai/diagnoses`；真实主：`POST /ai/advices`；真实备：AI `/v1/qa`；10 s 超时/熔断：故障注入 | 200 / 200 / 200 / 200 | mock STUB；真实主 `OK/MODEL`、`deepseek:DeepSeek-V4.1-Flash-1017`、5.036 s、审计 `llmCalled=true`；主故障切备 `OK/MODEL`、`qwen:Qwen/Qwen3.8-27B`、引用 KB-ROT-001；超时 DEGRADED/LLM_TIMEOUT；熔断 OPEN 后第 4 次 `llmCalled=false` | `c14-mock.json`、`c14-real.json`、`c14-real-failover.json`、`c14-audit.json`、`c14-circuit-*.json`、`c14-circuit-routing.json`、`c14-circuit-4-audit.json`、`c14-summary.txt` | PASS（mock/真实分列） |

### C-14 mock / 真实 / 本地故障注入严格分列

```text
mock=STUB(verified)
real_primary=OK provider=deepseek modelVersion=deepseek:DeepSeek-V4.1-Flash-1017
real_failover=OK provider=qwen modelVersion=qwen:Qwen/Qwen3.8-27B
real_timeout=DEGRADED endpoint=blackhole(timeout-probe,not-a-real-model)
real_circuit=OPEN endpoint=local-refused(not-a-real-provider)
```

- **mock 与真实严格分列**：C-14-mock 只证明规则桩/`mock=true`；C-14-real 证明真实主模型被调用（`source=MODEL`、`status=OK`、审计 `llmCalled=true`）；C-14-real-failover 证明主模型故障时真实备用 Qwen 成功。
- 真实主/备 key 从运行时 PID 1 的注入环境读入进程，只通过 docker compose 传给 `ai` 容器；未 echo、未写文件、未进 artifacts/报告。验收结束用空值重建 `ai` 容器，长驻容器不保留 key。
- C-06 的 10 s 超时探针与 C-14 熔断探针使用 compose 内 blackhole / `127.0.0.1:9` 故障注入，只证明超时降级、熔断打开和第 4 次 `llmCalled=false`，不代表真实模型超时/失败；真实主/备成功证据已单独分列。

## 3. 负向/返工用例 N-01～N-14

| 用例 | 断言 | 证据 | 结果 |
|---|---|---|---|
| N-01 | org3 改 org2 故障 → 403 FORBIDDEN，version 不变 | `n01.json` | PASS |
| N-02 | 越权关闭故障 → 403，状态非 CLOSED，健康快照逐字节不变 | `n02.json`、`n02-health.json` | PASS |
| N-03 | 越权 PUT/关闭隐患 → 403，状态非 CLOSED | `n03-put.json`、`n03.json` | PASS |
| N-04 | 越权改工单 → 403，title/version 不变 | `n04.json` | PASS |
| N-05 | 越权 transition（ASSIGN/CLOSE）→ 403+403，不级联关故障 | `n05-assign.json`、`n05-close.json` | PASS |
| N-06 | MAINTAINER ASSIGN → 403，version 不变 | `n06.json` | PASS |
| N-07 | 跨组织 sourceId 冲突 → 404/409，响应不泄漏他组织数据 | `n07.json` | PASS |
| N-08 | 降级且无引用时 citationMode=GENERAL | `c06.json` | PASS |
| N-09 | RECORDED 故障直接关闭 → 409 INVALID_TRANSITION，状态仍 RECORDED | `n09.json` | PASS |
| N-10 | OPEN 隐患直接关闭 → 409 INVALID_TRANSITION，状态仍 OPEN | `n10.json` | PASS |
| N-11 | STOP 告警 -20 + 故障 -30：明细含 ALARM/FAULT，Σdelta=-50，score=50，scoreReconciled=true | `n11.json` | PASS |
| N-12 | 跨组织 manual fault 调 `/ai/advices` → 403，审计计数不变，不泄漏故障名 | `n12.json` | PASS |
| N-13 | `audits?targetType=fault` → 200 且唯一 targetType=fault（枚举 17 类） | `n13.json` | PASS |
| N-14 | 熔断/未发请求第 4 次审计 `llmCalled=false`；前 3 次真实发送保持 true | `c14-circuit-4-audit.json`、`n14.json` | PASS |

另外 `N-AUDIT-ZERO`：N-01～N-05 前后目标审计总数不变（PASS）。`n00-health-before.json` 与 `n02-health.json` 完全一致。

## 4. 栈、迁移与资源

- `artifacts/p1/compose-ps.txt`：mysql/redis/backend/ai/frontend 均 Up（healthy），migrate Exit 0。
- `artifacts/p1/stack.txt`：`code_commit=ab6a701`，backend/ai image digest，MySQL 8.0.46、Redis 7.4.12、nginx 1.27.5，`:30030` health `phase=P1`，迁移 000001～000021。
- compose 资源限制：backend `mem_limit=512m`、`pids_limit=200`；ai `256m/100`；frontend `128m/100`；mysql `1g/300`；redis `256m/100`。
- 新增迁移 `000021_qa_message_kb_selection.sql` 追加 `qa_messages.knowledge_base_ids_json`；未改历史迁移。

## 5. 凭据与原文合规

- `grep -rlE '"snippet"|"content"|"answer"|"analysis"|"suggestions"|"question"' artifacts/p1` → 无匹配。
- `grep -rl 'eyJ' artifacts/p1` → 无匹配（无 JWT 落盘）。
- `admin-token.digest` 仅 sha256 前 12 位；审计只保留长度/引用 ID/模型版本/耗时/降级码/`llmCalled`，不含问答/建议正文。
- 未写入 base_url、API key、模型响应原文、知识片段；C-05 仅保留安全提示规则文本（非模型输出）。

## 6. 未执行项与已知限制

| 项目 | 状态 | 原因 |
|---|---|---|
| 真实 10 s 超时/真实熔断 | 故障注入，非真实模型失败 | 用 blackhole/本地拒绝端点验证降级与熔断逻辑；真实主/备成功已单独执行，不把故障注入写成真实模型故障。 |
| 真实机理模型 | **未提供，使用规则桩** | `mechanismMode=STUB`、`mock=true`、`modelVersion=rules-stub-v1`，不承诺准确率。 |
| 真实 SSO | **未接入** | P1 范围明确不做；使用 mock SSO。 |
| 前端 `e2e-real` | 已执行 | 本轮设置 `PDM_E2E_BASE_URL`/种子密码，98 tests 全过、0 skip。 |

## 7. 结论

- C-01～C-14 与 N-01～N-14：真实 MySQL 8 + Redis 7 compose 栈上全部 PASS（32 PASS / 0 FAIL / 0 UNVERIFIED，exit 0）。
- C-14：mock 与真实严格分列；真实主模型 DeepSeek 与真实备用 Qwen 均实际调用成功，超时/熔断为故障注入并单独标注。
- 代码层返工项（关闭状态机、健康台账合并、AI 建议先 scope 后审计、审计 targetType 17 类、`llmCalled` 真实标记、重生成保留 KB、消息游标清理、`degradedReasonCode` 传递）均有单测与真实栈 N 用例覆盖。
