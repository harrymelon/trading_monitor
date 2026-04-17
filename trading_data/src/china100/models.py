"""中国100指数数据模型（简化版）"""

from dataclasses import dataclass, field
from datetime import date
from decimal import Decimal
from typing import List


@dataclass
class Stock:
    """股票信息"""
    symbol: str                          # 股票代码
    name: str                            # 股票名称
    market: str                          # cn/hk/us
    price: Decimal                       # 股价（原始货币）
    price_usd: Decimal                   # 股价（美元）
    currency: str                        # CNY/HKD/USD
    float_shares: int                    # 流通股数
    float_market_cap_usd: Decimal        # 流通市值（美元）
    industry: str                        # 经营领域/行业
    is_financial: bool = False           # 是否金融股


@dataclass
class Constituent:
    """指数成分股"""
    rank: int                            # 排名
    symbol: str                          # 代码
    name: str                            # 名称
    market: str                          # 市场
    industry: str                        # 行业
    price_usd: Decimal                   # 股价（美元）
    float_market_cap_usd: Decimal        # 流通市值（美元）
    weight: Decimal                      # 权重(%)


@dataclass
class China100Index:
    """中国100指数"""
    calc_date: date                      # 计算日期
    base_date: date                      # 基期日期
    base_value: Decimal                  # 基期点位（默认1000）
    current_value: Decimal               # 当前点位
    total_market_cap_usd: Decimal        # 总市值（美元）
    constituents: List[Constituent] = field(default_factory=list)
