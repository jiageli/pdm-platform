# AI-CONTRACT — P0-A `/health`

> 阶段：P0-A｜服务：`pdm-ai`｜容器端口：`8090`（宿主仅回环）
> P0-A 不包含诊断/问答/RAG/知识库/模型调用；P1 契约在 P1 阶段另行定义。

## 1. 端点

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/health` | 无 | 存活/就绪探针，不访问业务库或外部模型 |

## 2. 请求

无参数、无请求体。`X-Request-ID` 可传但不作 P0-A 契约要求。

## 3. 响应 `200`

```json
{
  "status": "UP",
  "service": "pdm-ai",
  "phase": "P0-A",
  "model_configured": false
}
```

字段固定，不多不少：

| 字段 | 类型 | 说明 |
|---|---|---|
| `status` | string | 固定 `UP` |
| `service` | string | 默认 `pdm-ai`，可由 `PDM_AI_SERVICE_NAME` 覆盖 |
| `phase` | string | 固定 `P0-A` |
| `model_configured` | boolean | `PDM_LLM_BASE_URL/API_KEY/MODEL` 三者均非空才为 `true` |

响应不包含 `capabilities`、`contracts`、模型名、base URL、API Key 或用户原文。

## 4. 配置

| 变量 | 必填 | 默认 | 说明 |
|---|---|---|---|
| `PDM_AI_SERVICE_NAME` | 否 | `pdm-ai` | 健康响应中的服务名 |
| `PDM_LLM_BASE_URL` | 否 | 空 | P1 占位；P0-A 不使用 |
| `PDM_LLM_API_KEY` | 否 | 空 | 仅环境变量注入；不落仓库/日志 |
| `PDM_LLM_MODEL` | 否 | 空 | P1 占位；P0-A 不使用 |

`PDM_LLM_*` 全部为空、部分为空或格式任意均不阻止启动；P0-A 不校验也不调用它们。
端点、Key 与模型名均不进入 `/health` 响应；`Settings` 的整个 LLM 组
（base URL / API Key / model）均为 `repr=False`，避免误打日志泄露。
`GET /health` 不探测 LLM 端点，因此模型不可达不影响 P0-A 健康状态。

## 5. 启动与依赖

- 镜像：`deploy/ai.Dockerfile`，`uvicorn app.main:app --host 0.0.0.0 --port 8090`；
- `app.main` 模块导入不依赖 FastAPI；`create_app()` 内才 `import fastapi`；
- 模块级 `__getattr__` 在 uvicorn 读取 `app` 属性时构建 ASGI 应用；
- 测试只用标准库 `unittest`，不需要 fastapi/httpx/pytest。

## 6. 错误与降级

P0-A 只有只读健康端点，无业务错误码、无外部依赖调用。FastAPI 未安装时：

- `import app.main` 与 `health_payload()` 仍可用（测试/离线校验路径）；
- `create_app()` 会抛 `ModuleNotFoundError`，容器镜像构建已安装运行时依赖，
  因此不影响部署；该行为用于保证测试门禁不被第三方包绑架。

## 7. 明确非目标（P1）

诊断建议、知识库问答、文档切片/检索、embedding、联网检索、LLM 主备路由、
超时/重试/熔断、置信度阈值与安全拦截均不在 P0-A。P0-A 不提供相关路由，
也不对外宣称这些能力。
