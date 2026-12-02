# ai

Python FastAPI 服务，承载健康度、故障诊断与知识库问答（P1 阶段实现）。

```bash
python3 -m venv .venv && . .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --host 0.0.0.0 --port 8090
curl -sf http://127.0.0.1:8090/health
```

硬约束：

1. 无明确机理结论**不调**大模型；
2. 模型失败必须降级为规则建议并标注原因；
3. 回答必须带来源 ID，无命中就说不知道。
