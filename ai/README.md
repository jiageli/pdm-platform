# ai

PDM Python AI 服务（FastAPI，容器内 `:8090`，compose 仅回环映射）。

- **P0-A 兼容**：`GET /health` 字段固定为 `status/service/phase/model_configured`。
- **P0-B 默认面**：只挂载 `GET /health`；AI-02/AI-03 `/v1/*` 为 P1 能力，默认不挂载
  （`PDM_AI_ENABLE_V1` 未开），因此 P0-B 网络面上不存在未鉴权 AI 接口。
- **P1-ready 加法能力**：AI-02 诊断建议、AI-03 知识库问答、BM25/可选 embedding RAG、
  Qwen 主 / DeepSeek 备路由、安全拦截与规则降级。显式开启 `/v1` 时必须同时配置
  `PDM_AI_API_TOKEN`，否则启动失败（fail-closed）；所有 `/v1` 请求需 Bearer Token，
  请求体默认上限 1 MiB。
- **P0-B 后端不调用 AI**（阶段非目标），因此告警/健康度/监测主流程不受本服务影响。
  完整契约见 [`AI-CONTRACT.md`](AI-CONTRACT.md)。

## 文件

| 文件 | 说明 |
|---|---|
| `app/config.py` | 环境变量配置；LLM/备模型/embedding 密钥 `repr=False`；`PDM_LLM_*` 全空可启动 |
| `app/main.py` | `/health`、请求 ID/访问日志中间件、422/500 错误体；FastAPI 惰性导入 |
| `app/router.py` | AI-02/AI-03 编排、规则建议、引用、降级、安全二次校验 |
| `app/schemas.py` | Pydantic 请求/响应模型（camelCase，含常用输入别名） |
| `app/llm.py` | Qwen/DeepSeek 路由、10 s 超时、2 次重试、熔断、JSON 解析 |
| `app/mechanism.py` | `MODEL_SERVICE_URL` 适配器 + 阈值/置信度规则桩（STUB/STUB_FALLBACK） |
| `app/rag.py` | 文档切片、BM25 Top-5、来源 ID、可选 OpenAI 兼容 embedding |
| `app/safety.py` | 违禁/绝对化/超范围拦截、安全提示、日志脱敏 |
| `knowledge/` | 预置知识库 6 篇（旋转设备/电气/泵/安全/通用） |
| `tests/` | stdlib unittest + pytest 契约测试；无依赖时第三方测试自动 skip |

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
| `PDM_QWEN_BASE_URL/API_KEY/MODEL` | 否 | 空 | Qwen 主；兼容 `PDM_LLM_*` |
| `PDM_DEEPSEEK_BASE_URL/API_KEY/MODEL` | 否 | 空 | DeepSeek 备；兼容 `PDM_LLM_BACKUP_*` |
| `PDM_LLM_TIMEOUT_SECONDS` | 否 | `10` | 单次调用超时 |
| `PDM_LLM_MAX_RETRIES` | 否 | `2` | 重试次数（共 3 次尝试） |
| `PDM_LLM_CIRCUIT_FAILURES/COOLDOWN_SECONDS` | 否 | `3/60` | 熔断阈值/冷却 |
| `PDM_MODEL_SERVICE_URL`（别名 `MODEL_SERVICE_URL`） | 否 | 空 | 机理模型；空走规则桩 |
| `PDM_EMBEDDING_BASE_URL/API_KEY/MODEL` | 否 | 空 | 可选 embedding；空走 BM25 |
| `PDM_KNOWLEDGE_DIR` | 否 | `ai/knowledge` | 知识库目录 |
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

- 有 FastAPI/httpx/pydantic 的环境运行完整 63 项（模型路径使用 `httpx.MockTransport`）。
- 干净系统 Python 无第三方依赖时，stdlib 健康/懒导入/RAG/安全/机制测试仍通过，
  依赖 FastAPI 的测试自动 `skip`，不阻塞 P0-A 门禁；`skip` 数必须在报告中列明，
  不能写成“全量通过”。
- `delivery.yaml` 的 AI 门禁命令仍为 `cd ai && PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v`。

## 降级与安全

1. 无已知工况或机理置信度 <0.60：不调用 LLM，只展示/仅记录。
2. Qwen 失败切 DeepSeek；两者失败/熔断：规则建议 + `AI 生成失败`，不冒充模型输出。
3. 输出命中违禁/绝对化/超范围：重生成一次；二次命中降级为规则/知识库摘录。
4. RAG 无命中返回「不知道」，不编造引用；有命中必须带 `sourceId`。
5. 日志白名单字段，不写 question/prompt/answer 原文、API Key、Authorization、token。

## 明确边界

- 不做训练/标注/微调；模型只做集成。
- 不新建 `ai-service/`；不改 backend/frontend/openapi/history migrations。
- `/v1` 的 Bearer Token 只是 P1-ready 暴露前的准入闸；完整 JWT/RBAC、限流、多实例
  共享熔断仍属 P1，不在本节点验收范围。
- 联网检索、真实 embedding 不在本节点验收范围。
