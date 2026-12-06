# AI 服务镜像：Python 3.11 + FastAPI/uvicorn
FROM python:3.11-slim
ARG PIP_INDEX_URL=https://mirrors.aliyun.com/pypi/simple
WORKDIR /app
COPY ai/requirements.txt ./
RUN pip install --no-cache-dir -i "${PIP_INDEX_URL}" -r requirements.txt
COPY ai/ ./
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8090/health', timeout=5)" || exit 1
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8090"]
