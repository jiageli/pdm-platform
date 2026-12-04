# ai

PDM Python AI 服务（FastAPI，容器内 `:8090`）。

**P0-A 范围：仅 `GET /health`。** 不实现诊断、问答、RAG、模型调用或知识库；
这些能力属于 P1，P0-A 不引入对应依赖与路由。接口契约见
[`AI-CONTRACT.md`](AI-CONTRACT.md)。

## 文件

| 文件 | 说明 |
|---|---|
| `app/config.py` | 仅读环境变量；`PDM_LLM_*` 为 P1 占位，全空可启动；整个 LLM 组 `repr=False` |
| `app/main.py` | `health_payload()` 纯标准库；`create_app()` 内惰性导入 FastAPI |
| `tests/test_health.py` | health 字段/空配置/环境变量/密钥与端点不外泄，纯 `unittest` |
| `tests/test_lazy_import.py` | 子进程验证导入 `app.main` 不导入 fastapi |
| `requirements.txt` | 仅运行时 fastapi/uvicorn；测试零第三方依赖 |

`ai/tests/__init__.py` 为空文件（`unittest` 包标记）；测试未使用 `.venv`
`sys.path` 挂载，也不要求安装 pytest/httpx。

## 本地运行

```bash
cd ai
python3 -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 127.0.0.1 --port 8090
curl -sf http://127.0.0.1:8090/health
```

`app.main` 模块顶层不导入 FastAPI。`uvicorn app.main:app` 通过模块级
`__getattr__` 在首次取 `app` 属性时调用 `create_app()`；因此干净系统
Python 即使未安装 FastAPI，也能 `import app.main` 并调用
`health_payload()`。镜像内已安装依赖，容器启动方式不变。

## 测试（权威门禁，零第三方依赖）

```bash
cd ai
PYTHONNOUSERSITE=1 python3 -m unittest discover -s tests -v
PYTHONNOUSERSITE=1 python3 -c "from app.main import health_payload; assert health_payload()['status']=='UP'"
```

`delivery.yaml` 的 AI 命令与 `requirement.md` A-19 使用同一口径。
不安装 pytest，测试代码也不 import fastapi/httpx/pytest。

## 契约

`GET /health` → `200`

```json
{
  "status": "UP",
  "service": "pdm-ai",
  "phase": "P0-A",
  "model_configured": false
}
```

- 字段固定为 `status/service/phase/model_configured`，不宣称诊断/问答/知识库能力；
- `model_configured` 仅当 `PDM_LLM_BASE_URL`、`PDM_LLM_API_KEY`、`PDM_LLM_MODEL`
  三者都非空时为 `true`；
- 全部为空或部分为空均不阻止启动；
- 响应/日志不包含 base URL、API Key、模型名或用户输入。

## 安全与降级

- 无 LLM/RAG/机理调用，因此无网络出站与超时/重试/熔断路径；
- 配置只来自环境变量，API Key 不写入代码、配置模板、日志或响应；
- P0-A 不开放写接口，服务仅绑定回环（compose 映射 `127.0.0.1:8090`）。
