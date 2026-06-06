# trading_monitor Agent Instructions

## Required Session Reading

Before making changes in this repository, read `docs/architecture.md`.

That document is the stable architecture contract for the project. Keep changes aligned with its layer boundaries:

- `trading_helper` (Go / Hertz / `:8888`) owns business workflows, alert decisions, notification, and state.
- `trading_data` (Python / FastAPI / internal `:8000`) owns market-data access and normalizes external data sources for `trading_helper`.
- Docker runs both processes in one image via `start.sh`: `trading_data` starts first on container-local `127.0.0.1:8000`, then `trading_helper` starts in the foreground and serves `:8888`.

If you change behavior, update tests and keep documentation consistent with `docs/architecture.md`.
