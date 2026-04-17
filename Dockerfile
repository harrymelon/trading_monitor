# === Python build ===
FROM python:3.11-slim AS python-base
WORKDIR /app/trading_data
COPY trading_data/requirements.txt .
RUN pip install --no-cache-dir --prefer-binary -r requirements.txt
COPY trading_data/src /app/trading_data/src

# === Go build ===
FROM golang:1.18-alpine AS go-builder
WORKDIR /src
COPY trading_helper/go.mod trading_helper/go.sum ./
RUN go mod download
COPY trading_helper/ .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/trading_helper .

# === Final image ===
FROM python:3.11-slim
WORKDIR /app

# Copy Python app + deps
COPY --from=python-base /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=python-base /usr/local/bin/uvicorn /usr/local/bin/uvicorn
COPY --from=python-base /app/trading_data /app/trading_data

# Copy Go binary
COPY --from=go-builder /app/trading_helper /app/trading_helper

# Copy startup script
COPY start.sh /app/start.sh
RUN chmod +x /app/start.sh

EXPOSE 8888

CMD ["/app/start.sh"]
