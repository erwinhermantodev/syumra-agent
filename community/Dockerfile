FROM python:3.12-slim
WORKDIR /app
COPY community/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY community/ ./community/
ENV PYTHONPATH=/app
CMD ["uvicorn", "community.gateway.router:app", "--host", "0.0.0.0", "--port", "8083"]
