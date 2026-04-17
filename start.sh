#!/bin/sh

# Start Python data service in background
cd /app/trading_data
uvicorn src.server:app --host 127.0.0.1 --port 8000 &

# Wait for Python service to be ready
sleep 2

# Start Go service in foreground
export TRADING_DATA_HOST=http://127.0.0.1:8000
cd /app
exec ./trading_helper
