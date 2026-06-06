# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with this repository.

## Required Session Reading

Read `docs/architecture.md` at the start of every session before editing code or docs.

The architecture document is the project's stable contract. Follow its layer boundaries:

- `trading_helper` (Go / Hertz / `:8888`) runs business workflows, alert decisions, notifications, and state.
- `trading_data` (Python / FastAPI / internal `:8000`) wraps external market-data sources for `trading_helper`.
- Docker runs both services in one image through `start.sh`: `trading_data` starts first on container-local `127.0.0.1:8000`, then `trading_helper` runs in the foreground and exposes `:8888`.

Keep implementation notes, tests, and operational docs consistent with `docs/architecture.md`.
