# ai

PDM Python AI 服务（FastAPI，容器内 `:8090`，compose 仅回环映射）。

- **P0-A 兼容**：`GET /health` 字段固定为 `status/service/phase/model_configured`。
- **P0-B 默认面**：只挂载 `GET /health`；AI-02/AI-03 `/v1/*` 为 P1 能力，默认不挂载
  （`PDM_AI_ENABLE_V1` 未开），因此 P0-B 网络面上不存在未鉴权 AI 接口。
- **P2 集成口径**：AI 仍是内网能力面，不新增公网接口；接受 P2 变量名 `PDM_MODEL_MODE`
  （`PDM_MECHANISM_MODE` 优先），`/v1/contracts` 对 remote 不再误标 mock、不再把
  `rules-stub-v1` 当远程模型版本。FR-22 的心跳/熔断/补偿由 backend 负责。
- **P1 加法能力**：AI-02 诊断建议、AI-03 知识库问答、BM25/可选 embedding RAG、
  主/备模型路由（10 s 超时 + 2 次快速重试 + 熔断 + 12 s 总预算）、安全拦截与规则降级、
  `stub/mock/remote` 机理适配、引用白名单。状态如实使用
  `OK/DEGRADED/FAILED/BLOCKED/NO_HIT/NO_MECHANISM`，规则兜底不标 `OK`。
  显式开启 `/v1` 时必须同时配置 `PDM_AI_API_TOKEN`，否则启动失败（fail-closed）；
  所有 `/v1` 请求需 Bearer Token，请求体默认上限 1 MiB。
- **P0-B 后端不调用 AI**（阶段非目标），因此告警/健康度/监测主流程不受本服务影响。
  完整契约见 [`AI-CONTRACT.md`](AI-CONTRACT.md)。

## 文件

| 文件 | 说明 |
|---|---|
| `app/config.py` | 环境变量配置；LLM/备模型/embedding 密钥 `repr=False`；`PDM_LLM_*` 全空可启动 |
| `app/main.py` | `/health`、请求 ID/访问日志中间件、422/500 错误体；FastAPI 惰性导入 |
| `app/router.py` | AI-02/AI-03 编排、规则建议、引用白名单、真实状态、降级、安全二次校验 |
| `app/schemas.py` | Pydantic 请求/响应模型（camelCase，含常用输入别名） |
| `app/llm.py` | 主/备路由、完整端点、10 s 超时、2 次快速重试、熔断、12 s 总预算、JSON 解析 |
| `app/mechanism.py` | `stub/mock/remote` 适配器 + 阈值/置信度规则桩（STUB/STUB_FALLBACK） |
| `app/rag.py` | 文档切片、BM25 Top-5、来源 ID、可选 OpenAI 兼容 embedding |
| `app/safety.py` | 违禁/绝对化/超范围拦截、安全提示、日志脱敏 |
| `knowledge/` | 预置知识库 6 篇（旋转设备/电气/泵/安全/通用） |
| `tests/` | stdlib unittest + pytest 契约测试；安装 requirements 后 105 项全部执行、0 skip（含 P2 路由/机理/安全/有界 RAG 用例） |
| `scripts/real_llm_probe.py` | 可选真实 LLM 元数据探针；无 Key 时输出 `realCall=false`，不落模型原文/端点/密钥 |

## 运行

```bash
cd ai
python3 -m venv .venv && . .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 127.0.0.1 --port 8090
curl -sf http://127.0.0.1:8090/health
# P0-B 默认没有 /v1；仅 P1 联调时显式开启：
#   PDM_AI_ENABLE_V1=true PDM_AI_API_TOKEN='<runtime-secret>' \
#   uvicorn app.main:app --host 127.0.0.1 --port 8090
# curl -s -H "Authorization: Bearer <runtime-secret>" \
#   http://127.0.0.1:8090/v1/contracts
```

`deploy/ai.Dockerfile` 不变：安装 `ai/requirements.txt` 后执行
`uvicorn app.main:app --host 0.0.0.0 --port 8090`。`app.main` 顶层仍只导入标准库，
`uvicorn app.main:app` 通过模块级 `__getattr__` 在首次取 `app` 时构建 ASGI 应用。

## 配置

所有值来自环境变量，仓库/日志/响应不落密钥。

| 变量 | 必填 | 默认 | 说明 |
|---|---|---|---|
| `PDM_AI_SERVICE_NAME` | 否 | `pdm-ai` | `/health` 服务名 |
| `PDM_LLM_BASE_URL/API_KEY/MODEL` | 否 | 空 | 主模型；Base URL 是**完整 chat/completions 端点**，不再拼接 |
| `PDM_LLM_FALLBACK_BASE_URL/API_KEY/MODEL` | 否 | 空 | 备用模型；兼容 `PDM_DEEPSEEK_*` |
| `PDM_LLM_TIMEOUT_SECONDS` | 否 | `10` | 单次调用超时；超时不重试 |
| `PDM_LLM_MAX_RETRIES` | 否 | `2` | 快速错误重试次数（共 3 次尝试） |
| `PDM_LLM_TOTAL_BUDGET_SECONDS` | 否 | `12` | 同步调用总预算，超预算立即降级 |
| `PDM_LLM_CIRCUIT_FAILURES/COOLDOWN_SECONDS` | 否 | `3/60` | 熔断阈值/冷却 |
| `PDM_LLM_DISABLE_THINKING` | 否 | `true` | 关闭推理模型隐藏思考（`chat_template_kwargs.enable_thinking=false`），降低 10 s 超时风险；provider 拒绝该扩展时自动回退一次 |
| `PDM_MECHANISM_MODE` | 否 | `stub` | `stub`/`mock`/`remote`；`mock` 才启用 `mockScenario`；优先于 P2 别名 |
| `PDM_MODEL_MODE` | 否 | 空 | P2 交付契约别名（`stub`/`remote`）；`PDM_MECHANISM_MODE` 存在时忽略 |
| `PDM_MODEL_SERVICE_URL`（别名 `MODEL_SERVICE_URL`） | 否 | 空 | `remote` 模式机理服务；空/失败走 `STUB_FALLBACK` |
| `PDM_EMBEDDING_BASE_URL/API_KEY/MODEL` | 否 | 空 | 可选 embedding；空走 BM25 |
| `PDM_KNOWLEDGE_DIR` | 否 | `ai/knowledge` | 知识库目录；逐文件读取，受下列上限约束 |
| `PDM_KNOWLEDGE_MAX_DOCUMENTS` | 否 | `2000` | 知识库文档数上限（有界加载） |
| `PDM_KNOWLEDGE_MAX_TOTAL_BYTES` | 否 | `16000000` | 知识库总字节上限 |
| `PDM_KNOWLEDGE_MAX_DOCUMENT_BYTES` | 否 | `2000000` | 单文档字节上限；超限跳过 |
| `PDM_WEB_SEARCH_DEFAULT` | 否 | `false` | 联网开关默认值 |
| `PDM_LOG_LEVEL` | 否 | `INFO` | 日志级别 |
| `PDM_AI_ENABLE_V1` | 否 | `false` | 是否挂载 P1 `/v1/*`；P0-B 默认关 |
| `PDM_AI_API_TOKEN` | 开 `/v1` 时必填 | 空 | `/v1` Bearer Token；空值 + 开启时启动失败 |
| `PDM_AI_MAX_BODY_BYTES` | 否 | `1048576` | `/v1` 请求体上限（Content-Length） |

`PDM_LLM_*` 全空、部分为空或格式任意均不阻止启动；模型不可达只影响 AI-02/03
的 `source/degraded`，不影响 `/health`。

## 测试

```bash
cd ai
pytest -q
PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v
```

- 安装 `requirements.txt` 后运行完整 105 项（单元测试的模型路径使用 `httpx.MockTransport`，0 skip）。
- 干净系统 Python 无第三方依赖时依赖 FastAPI 的测试会自动 `skip`，只用于本地语法检查；
  **P1 门禁必须在 venv 中运行并要求 0 skip**，报告不得把带 skip 的运行写成全量通过。
- 真实 LLM 验证不放进 pytest（避免联网测试污染门禁），由独立 C-14 进程级脚本执行并分列证据。
- P2 可选真实调用探针（元数据 only，不落原文/端点/密钥）：
  ```bash
  cd ai && ../.venv/bin/python scripts/real_llm_probe.py
  ```
  未注入 `PDM_LLM_API_KEY` 时输出 `{"realCall":false,"status":"SKIPPED",...}`，报告必须写
  「未执行真实调用，使用 mock」，不得把它写成真实模型通过。
- `delivery.yaml` 的 AI 门禁命令仍为 `cd ai && PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v`。

## 降级与安全

1. 无已知工况或机理置信度 <0.60：`status=NO_MECHANISM`，不调用 LLM，只展示/仅记录。
2. 主模型失败切备用；两者失败/熔断/超预算：规则建议 + `AI 生成失败` + `retryable=true`，不冒充模型输出。
3. 输出命中违禁/绝对化/超范围：重生成一次；二次命中降级为规则/知识库摘录。
4. RAG 无命中返回「不知道」，不编造引用；有命中必须带白名单内 `sourceId/chunkId`，越界引用降级为摘录。
5. 日志白名单字段，不写 question/prompt/answer 原文、API Key、Authorization、token。

## 明确边界

- 不做训练/标注/微调；模型只做集成。
- 不新建 `ai-service/`；不改 backend/frontend/openapi/history migrations。
- `/v1` 的 Bearer Token 只是 P1-ready 暴露前的准入闸；完整 JWT/RBAC、限流、多实例
  共享熔断仍属 P1，不在本节点验收范围。
- 联网检索、真实 embedding 不在本节点验收范围。
