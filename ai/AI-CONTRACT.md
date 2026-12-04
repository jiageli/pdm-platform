# AI-CONTRACT — PDM AI Service（AI-02 / AI-03）

> 服务：`pdm-ai`｜容器端口：`8090`（compose 仅映射 `127.0.0.1`）
> `GET /health` 保持 P0-A 契约不变；AI-02/AI-03 为**P1 加法接口**，P0-B 默认**不挂载**、
> 后端不调用，供 P1 诊断/知识库问答接入。P0-B 的时序、告警、健康度主流程不依赖本服务。

## 0. 暴露策略（P0-B）

| 配置 | 默认 | 行为 |
|---|---|---|
| `PDM_AI_ENABLE_V1` | `false` | `false` 时只挂载 `GET /health`，所有 `/v1/*` 返回 404 |
| `PDM_AI_API_TOKEN` | 空 | 开启 `/v1` 时必填；缺失则 `create_app` 直接抛错（fail-closed） |
| `PDM_AI_MAX_BODY_BYTES` | `1048576` | `/v1` 请求 `Content-Length` 超限返回 413 |

开启 `/v1` 后，除 `/health` 外的 AI 请求必须携带
`Authorization: Bearer <PDM_AI_API_TOKEN>`，缺失/错误返回 401
`{code:"UNAUTHORIZED",message,requestId}`；请求体过大返回 413
`{code:"PAYLOAD_TOO_LARGE",message,requestId}`。Token 走常量时间比较，不写日志/响应。
完整 JWT/RBAC、限流、网关暴露仍属 P1，不因本开关自动获得。

## 1. 端点

| 方法 | 路径 | 契约 | 说明 |
|---|---|---|---|
| GET | `/health` | P0-A | 存活/就绪探针；不访问业务库/模型；匿名 |
| GET | `/v1/contracts` | — | 能力、置信度阈值、路由状态；不返回密钥/端点 |
| GET | `/v1/routing` | — | Qwen/DeepSeek 熔断状态；不返回密钥/端点 |
| POST | `/v1/diagnose` | AI-02 | 机理适配 + 两段式建议 |
| POST | `/api/v1/ai/diagnose` | AI-02 | 同上（nginx `/api/` 兼容别名） |
| POST | `/v1/qa` | AI-03 | 知识库问答 + 引用 |
| POST | `/api/v1/ai/qa` | AI-03 | 同上（nginx `/api/` 兼容别名） |
| POST | `/v1/rag/search` | — | Top-5 检索调试；不生成答案 |
| GET | `/v1/knowledge/bases` | — | 知识库列表与切片统计 |

> 上表 `/v1/*` 仅在 `PDM_AI_ENABLE_V1=true` 且配置 Token 时存在；P0-B 部署不开启。

兼容别名（`include_in_schema=false`）：`/diagnose`、`/ai/diagnose`、
`/api/v1/ai/diagnosis`、`/qa`、`/ai/qa`、`/api/v1/ai/rag/search`。

所有响应回显 `requestId`，并设置 `X-Request-ID` 响应头；优先级
`X-Request-ID 请求头 > body.requestId > 服务端生成`。

## 2. `GET /health`（P0-A 不变）

```json
{"status":"UP","service":"pdm-ai","phase":"P0-A","model_configured":false}
```

字段固定为 `status/service/phase/model_configured`，不增加 capabilities，
不返回 base URL、API Key 或模型名。`PDM_LLM_*` 全空/部分为空均可启动。

## 3. AI-02 — 诊断建议

### 3.1 请求（字段可省略；支持常见别名）

```json
{
  "requestId": "req-1",
  "equipmentId": "1001",
  "equipmentName": "1#给水泵",
  "equipmentType": "PUMP",
  "condition": "30HZ",
  "speedHz": 30,
  "telemetry": [
    {"pointId":"11","paramCode":"VIB","value":92,"thresholdValue":80,
     "unit":"mm/s","quality":"GOOD","direction":"HIGH"}
  ],
  "alarms": [
    {"alarmId":"9","level":"ALARM","type":"THRESHOLD","paramCode":"VIB",
     "value":92,"thresholdValue":80}
  ],
  "faults": [{"faultCode":"BEARING_WEAR","name":"轴承磨损","probability":0.84}],
  "knowledgeBaseIds": ["rotating-equipment"],
  "webEnabled": false,
  "topK": 5
}
```

别名：`deviceId→equipmentId`、`deviceName→equipmentName`、
`operatingCondition→condition`、`speed→speedHz`、
`sensorData/signals/points→telemetry`、`confidence/prob→probability`、
`kbIds→knowledgeBaseIds`、`webSearch→webEnabled`。
`topK` 固定上限 5；`value` 必须是有限数（NaN/Inf 返回 422）。

### 3.2 响应

```json
{
  "contract": "AI-02",
  "requestId": "req-1",
  "status": "OK",
  "analysis": "工况 30HZ；轴承磨损/点蚀 置信度 0.84（确认）……≤300字",
  "suggestions": ["1. 复测并记录轴承振动与温度，对象：……；频次：……；时限：……。"],
  "suggestionText": "1. ……\n2. ……",
  "actions": [
    {"index":1,"action":"复测并记录轴承振动与温度","object":"1#给水泵轴承",
     "frequency":"每 8 小时 1 次","deadline":"48 小时内完成趋势复核","text":"……"}
  ],
  "confidence": 0.84,
  "confidenceLabel": "CONFIRMED",
  "confidenceText": "确认",
  "safetyNotice": "涉拆解作业：……禁止带压/带温拆卸。……",
  "citations": [
    {"sourceId":"KB-ROT-001","title":"旋转设备振动与轴承劣化判断",
     "snippet":"……","score":0.82,"knowledgeBaseId":"rotating-equipment",
     "chunkId":"KB-ROT-001#000","source":"KB"}
  ],
  "citationMode": "KB",
  "source": "MODEL",
  "degraded": false,
  "degradedReason": null,
  "safetyRetries": 0,
  "modelVersion": "qwen:qwen-max",
  "mechanism": {
    "contract":"AI-02","mode":"STUB","modelVersion":"rules-stub-v1",
    "condition":"30HZ","diagnosisEligible":true,
    "faults":[{"faultCode":"BEARING_WEAR","name":"轴承磨损/点蚀",
               "probability":0.84,"confidenceLabel":"CONFIRMED",
               "evidence":["……"],"severity":"MEDIUM"}],
    "notes":["规则桩依据 … 生成候选，未使用训练模型"],
    "source":"RULE_STUB","fallbackReason":null
  },
  "webEnabled": false,
  "webStatus": "DISABLED",
  "generatedAt": "2026-12-04T08:00:00.000Z"
}
```

约束：

| 项 | 规则 |
|---|---|
| `analysis` | ≤300 字；说明工况、机理证据、置信度、stub/模型版本 |
| `suggestions` / `suggestionText` | 编号建议合计 ≤300 字；每条含动作+对象+频次/时限 |
| 置信度 | `≥0.75 CONFIRMED/确认`；`0.60~0.75 SUSPECTED/疑似观察`；`<0.60 RECORDED/仅记录` |
| 调用大模型条件 | 工况已知且有 `probability≥0.60` 的机理候选；否则不调用，返回规则/通用建议 |
| 安全提示 | 涉停送电/电气、拆解、高空/吊装、受限空间自动追加对应提示；始终附基础能量隔离提示 |
| 引用 | 有命中 `citationMode=KB` 且每条带 `sourceId`；无命中 `citationMode=GENERAL`，分析标注「通用建议」 |
| 模型失败 | `source=RULES`、`status=DEGRADED`、`degradedReason` 含「AI 生成失败」，返回规则建议 |
| 安全二次命中 | 第一次命中后重生成一次；第二次仍命中则降级规则建议，`safetyRetries=2` |
| 输入安全拦截 | 返回 `status=BLOCKED`、空建议、`source=RULES`，不调用机理/LLM |

### 3.3 机理适配

- `MODEL_SERVICE_URL` 或 `PDM_MODEL_SERVICE_URL` 可配；POST 观测数据，超时默认 10 s。
- 未配置：`mode=STUB`、`modelVersion=rules-stub-v1`，按阈值/方向/告警等级/置信度生成 Top3。
- 配置但调用失败/响应非法：`mode=STUB_FALLBACK`、`fallbackReason=MODEL_SERVICE_UNAVAILABLE`，
  不泄露上游地址或异常原文。
- 远程返回的 `mode/modelVersion` 原样保留，不把远程 stub 冒充训练模型。
- 工况：`speedHz ∈ 19–21 / 28.5–31.5 / 38–42` → `20HZ/30HZ/40HZ`；
  缺失/带外 → `UNKNOWN`，只展示、不推理。

## 4. AI-03 — 知识库问答

### 4.1 请求

```json
{
  "requestId": "qa-1",
  "question": "轴承振动升高如何复测？",
  "knowledgeBaseIds": ["rotating-equipment", "safety"],
  "webEnabled": false,
  "topK": 5,
  "documents": [
    {"sourceId":"KB-ADHOC-1","title":"临时文档","text":"……","knowledgeBaseId":"inline"}
  ]
}
```

- `question/query/q` 均可；`kbIds` 支持多选；`documents` 为可选请求内文档（不落盘）。
- `webEnabled` 默认 `false`；P0-B 未配置联网检索 provider，开启时
  `webStatus=NOT_CONFIGURED`，只使用本地知识库，不伪造外部来源。

### 4.2 响应

```json
{
  "contract": "AI-03",
  "requestId": "qa-1",
  "status": "OK",
  "answer": "根据 KB-ROT-001，……参考来源：KB-ROT-001",
  "citations": [{"sourceId":"KB-ROT-001","title":"……","snippet":"……",
                 "score":0.91,"knowledgeBaseId":"rotating-equipment",
                 "chunkId":"KB-ROT-001#000","source":"KB"}],
  "citationMode": "KB",
  "noHit": false,
  "blocked": false,
  "source": "MODEL",
  "safetyNotice": "……",
  "degraded": false,
  "degradedReason": null,
  "safetyRetries": 0,
  "modelVersion": "qwen:qwen-max",
  "webEnabled": false,
  "webStatus": "DISABLED",
  "generatedAt": "2026-12-04T08:00:00.000Z"
}
```

- 无命中：`status=NO_HIT`、`noHit=true`、`citations=[]`、`source=GENERAL`，
  答案明确包含「不知道」；**不调用 LLM**，不编造来源。
- 有命中但模型不可用/失败：返回知识库摘录（`source=RAG`），仍带真实 `sourceId`，
  `degradedReason` 含「AI 生成失败」。
- 模型答案必须带引用 ID；若模型漏写，服务端追加 Top1 `参考来源：<sourceId>`。
- 安全命中输入直接 `blocked=true`；模型输出连续两次命中则降级为知识库摘录。

## 5. RAG

- 切片：约 320 字/片、64 字重叠；保留 `sourceId` / `chunkId` / `knowledgeBaseId`。
- 检索：中文按 bigram、英文按词做 BM25（k1=1.5, b=0.75），Top-5；
  查询 token 覆盖率 <20% 视为无命中，避免单个常用词造成伪引用。
- 可选 embedding：`PDM_EMBEDDING_BASE_URL/API_KEY/MODEL` 全配时做
  BM25+余弦混合；调用失败自动回退 BM25，不阻塞问答。
- 多知识库：`knowledgeBaseIds` 为空=全部；未知 ID=无命中。
- 预置知识库：`ai/knowledge/{rotating,electrical,pump,safety,general}/*.md`。

## 6. LLM 路由与降级

| 配置 | 变量 |
|---|---|
| Qwen 主 | `PDM_QWEN_BASE_URL/API_KEY/MODEL`，兼容 `PDM_LLM_BASE_URL/API_KEY/MODEL` |
| DeepSeek 备 | `PDM_DEEPSEEK_BASE_URL/API_KEY/MODEL`，兼容 `PDM_LLM_BACKUP_*`/`PDM_LLM_FALLBACK_*` |
| 超时 | `PDM_LLM_TIMEOUT_SECONDS`，默认 `10` |
| 重试 | `PDM_LLM_MAX_RETRIES`，默认 `2`（共 3 次尝试；超时/429/5xx/网络错误重试） |
| 熔断 | `PDM_LLM_CIRCUIT_FAILURES=3`，`PDM_LLM_CIRCUIT_COOLDOWN_SECONDS=60` |
| 机理服务 | `PDM_MODEL_SERVICE_URL` 或 `MODEL_SERVICE_URL` |
| 嵌入 | `PDM_EMBEDDING_BASE_URL/API_KEY/MODEL`（可选） |

行为：Qwen 失败自动切 DeepSeek；单 provider 连续 3 次失败熔断 60 s，
冷却后放行一次半开探测。两者均不可用/失败时，AI-02/AI-03 均降级为规则或
知识库摘录，响应含「AI 生成失败」；**不会**把 mock 或规则结果标成 `source=MODEL`。

## 7. 安全

- 三类规则：`FORBIDDEN_OPERATION`（短接、旁路/屏蔽保护、取消联锁、带电作业、
  带压紧固、无票操作等）、`ABSOLUTE_CLAIM`（保证、绝对、100%、零风险、永不、
  彻底解决等）、`OUT_OF_SCOPE`（修改保护定值、改写 PLC、关闭报警、删除日志等）。
- 「禁止带电作业」「不得短接」等**否定式安全提示**不算违规；
  `绝对压力/温度/值` 等技术术语不算绝对化。
- 输出第一次命中：带更严格约束重生成一次；第二次命中：降级规则/摘录，
  `safetyRetries=2`。输入命中直接 `BLOCKED`。
- 日志只写白名单结构化字段（requestId/contract/status/provider/errorCode/
  duration/routing 状态），**不写** question/prompt/answer/用户原文、API Key、
  Authorization、token；异常只记录类型，不打印上游 URL/响应体。

## 8. 错误

- 请求校验失败：HTTP 422
  `{"code":"VALIDATION_ERROR","message":"请求参数校验失败","requestId":"…","details":[{"loc":[],"type":"…","msg":"…"}]}`
  （不回显用户原始输入）。
- 未处理异常：HTTP 500 `{"code":"INTERNAL_ERROR","message":"AI 服务内部错误","requestId":"…"}`。
- 业务降级不返回 5xx，由响应中的 `status/degraded/degradedReason` 表达，避免阻断调用方。

## 9. 测试

```bash
cd ai
python3 -m venv .venv && . .venv/bin/activate
pip install -r requirements.txt
pytest -q
PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v
```

`pytest` 覆盖：AI-02/03 输入输出、0.75/0.60 阈值、机制 stub/远程失败、
Qwen 主/DeepSeek 备/重试/熔断、安全拦截与二次命中降级、BM25/多知识库/引用、
无命中「不知道」、密钥与用户原文不入响应/日志。模型路径使用
`httpx.MockTransport`，未配置真实端点时**不声称**完成真实模型调用。

## 10. 已知限制

- P0-B 后端未接入 AI；AI 接口不参与时序/告警主链路（符合阶段非目标）。
- 机理为规则桩，不是训练模型；真实机理服务需另行提供并保持响应字段。
- 联网检索无 provider，默认关闭；开启时只标注未配置，不编造外部来源。
- embedding 路径仅实现 OpenAI 兼容协议，未在真实服务上验收。
- 单实例内存 BM25；知识库规模大时需换持久化检索/向量库。
- 未实现鉴权/RBAC；AI 服务仅回环映射，生产接入需由网关补齐 JWT/租户校验。
