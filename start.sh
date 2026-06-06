#!/bin/sh

# Start Python data service in background
export PYTHONPATH=/app/trading_data/src${PYTHONPATH:+:$PYTHONPATH}
cd /app/trading_data
uvicorn src.server:app --host 127.0.0.1 --port 8000 &
PYTHON_PID=$!

# Wait for Python service to be ready
python - <<'PY'
import sys
import time
import urllib.request

for _ in range(30):
    try:
        with urllib.request.urlopen("http://127.0.0.1:8000/health", timeout=1) as resp:
            if resp.status == 200:
                sys.exit(0)
    except Exception:
        time.sleep(1)

sys.exit(1)
PY
if [ $? -ne 0 ]; then
  echo "Python data service failed to become ready" >&2
  kill "$PYTHON_PID" 2>/dev/null
  wait "$PYTHON_PID" 2>/dev/null
  exit 1
fi

# Start Go service in foreground
export TRADING_DATA_HOST=http://127.0.0.1:8000
cd /app
exec ./trading_helper
