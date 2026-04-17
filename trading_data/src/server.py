from __future__ import annotations

import datetime as dt
import json
import os
from decimal import Decimal
from typing import Any

import akshare as ak
import numpy as np
import pandas as pd
from fastapi import FastAPI, Query

# 导入中国100指数服务
from china100.service import get_service as get_china100_service


def _is_truthy(value: str | None) -> bool:
    return (value or "").strip().lower() in {"1", "true", "yes", "on"}


def _enable_local_direct_mode() -> None:
    # 默认本地请求不走代理，可用 LOCAL_NO_PROXY=0 显式关闭。
    if not _is_truthy(os.getenv("LOCAL_NO_PROXY", "1")):
        return

    no_proxy_hosts = {"127.0.0.1", "localhost", "::1"}
    existing = os.getenv("NO_PROXY") or os.getenv("no_proxy") or ""
    merged = {x.strip() for x in existing.split(",") if x.strip()} | no_proxy_hosts
    merged_value = ",".join(sorted(merged))
    os.environ["NO_PROXY"] = merged_value
    os.environ["no_proxy"] = merged_value

    # 如需强制全局直连（连外网也不走代理），显式开启 LOCAL_DISABLE_ALL_PROXY=1。
    if _is_truthy(os.getenv("LOCAL_DISABLE_ALL_PROXY", "0")):
        for key in (
            "http_proxy",
            "https_proxy",
            "HTTP_PROXY",
            "HTTPS_PROXY",
            "all_proxy",
            "ALL_PROXY",
        ):
            os.environ.pop(key, None)


_enable_local_direct_mode()

app = FastAPI(title="AkShare HTTP Gateway", version="0.1.0")


def _convert_to_jsonable(data: Any) -> Any:
    if isinstance(data, pd.DataFrame):
        return json.loads(data.to_json(orient="records", force_ascii=False, date_format="iso"))

    if isinstance(data, pd.Series):
        return data.to_dict()

    if isinstance(data, np.ndarray):
        return data.tolist()

    if isinstance(data, (np.integer, np.floating)):
        return data.item()

    if isinstance(data, Decimal):
        return float(data)

    if isinstance(data, (dt.datetime, dt.date, dt.time)):
        return data.isoformat()

    if isinstance(data, dict):
        return {k: _convert_to_jsonable(v) for k, v in data.items()}

    if isinstance(data, (list, tuple, set)):
        return [_convert_to_jsonable(x) for x in data]

    return data


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/futures/sina")
def futures_sina(symbol: str = Query(default="SR0")) -> dict[str, Any]:
    df = ak.futures_zh_daily_sina(symbol=symbol)
    return {"status": "ok", "data": df.to_dict(orient="records")}


# ==================== 指数接口（新浪数据源） ====================

@app.get("/stocks/sina")
def stocks_sina(symbol: str = Query(default="sh000001")) -> dict[str, Any]:
    """
    新浪数据源-指数历史行情数据（A股指数）
    创业板指: sz399006
    上证指数: sh000001
    深证成指: sz399001
    沪深300: sh000300
    """
    df = ak.stock_zh_index_daily(symbol=symbol)
    return {"status": "ok", "data": _convert_to_jsonable(df)}


@app.get("/stocks_us/sina")
def stocks_us_sina(symbol: str = Query(default=".INX")) -> dict[str, Any]:
    """
    新浪数据源-美股指数历史行情数据
    纳斯达克100: .NDX
    纳斯达克综合: .IXIC
    标普500: .INX
    道琼斯: .DJI
    """
    df = ak.index_us_stock_sina(symbol=symbol)
    return {"status": "ok", "data": _convert_to_jsonable(df)}


# ==================== 中国100指数接口 ====================

@app.get("/china100/constituents")
def china100_constituents(
    top_n: int = Query(default=0, description="返回前N只成分股，0表示全部"),
    force_refresh: bool = Query(default=False, description="是否强制刷新数据")
) -> dict[str, Any]:
    """
    获取中国100指数成分股列表
    
    中国100指数：跟踪在美股、港股、A股上市的中国非金融公司，按流通市值加权
    
    Args:
        top_n: 返回前N只成分股，默认为0表示返回全部100只
        force_refresh: 是否强制刷新（重新采集），默认False使用当天缓存
        
    Returns:
        {
            "status": "ok",
            "data": {
                "calc_date": "2026-03-10",
                "total_market_cap_usd": "1.2T",
                "constituent_count": 100,
                "excluded_financial": [...],  # 被排除的金融类公司
                "constituents": [
                    {
                        "rank": 1,
                        "symbol": "0700.HK",
                        "name": "腾讯控股",
                        "market": "hk",
                        "industry": "互联网服务",
                        "price_usd": 45.50,
                        "float_market_cap_usd": "350B",
                        "weight": 12.5
                    },
                    ...
                ]
            }
        }
    """
    service = get_china100_service()
    
    if top_n > 0:
        result = service.get_top_constituents(top_n=top_n)
    else:
        result = service.get_constituents(force_refresh=force_refresh)
    
    return result


@app.get("/china100/distribution")
def china100_distribution() -> dict[str, Any]:
    """
    获取中国100指数市场分布和行业分布
    
    Returns:
        {
            "status": "ok",
            "data": {
                "calc_date": "2026-03-10",
                "by_market": {
                    "cn": {"count": 40, "weight": 35.5},
                    "hk": {"count": 35, "weight": 40.2},
                    "us": {"count": 25, "weight": 24.3}
                },
                "by_industry": {...}
            }
        }
    """
    service = get_china100_service()
    return service.get_market_distribution()


@app.post("/china100/recalculate")
def china100_recalculate() -> dict[str, Any]:
    """
    手动触发中国100指数重新计算
    
    此接口会清除缓存，实时采集最新数据并重新计算成分股
    主要用于每天手动更新数据
    """
    service = get_china100_service()
    return service.recalculate()


@app.get("/china100/excluded")
def china100_excluded() -> dict[str, Any]:
    """
    获取被排除的股票列表
    
    包括：
    1. 金融类公司（如富途控股等）
    2. 市值低于100亿美元的美股中概股
    3. 无市值数据的股票
    """
    service = get_china100_service()
    return service.get_excluded_stocks()


# =========================================================

if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=8000)
