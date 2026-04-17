"""指数计算器"""

import re
from datetime import date
from decimal import Decimal, ROUND_HALF_UP
from typing import List, Dict, Tuple

from china100.models import Stock, Constituent, China100Index
from china100.config import BASE_DATE, BASE_VALUE


def _normalize_company_name(name: str) -> str:
    """
    标准化公司名称，用于去重
    去掉 -R, -W, -WR, -S, -SW, -SWR 等后缀
    """
    # 去掉常见的后缀（按长度从长到短匹配，避免部分匹配问题）
    name = re.sub(r'-SWR$', '', name)  # 先匹配-SWR
    name = re.sub(r'-SW$', '', name)   # 再匹配-SW
    name = re.sub(r'-WR$', '', name)   # 再匹配-WR
    name = re.sub(r'-R$', '', name)    # 再匹配-R
    name = re.sub(r'-W$', '', name)    # 再匹配-W
    name = re.sub(r'-S$', '', name)    # 再匹配-S
    name = re.sub(r'股份$', '', name)  # 去掉"股份"后缀
    return name.strip()


def _deduplicate_stocks(stocks: List[Stock]) -> Tuple[List[Stock], List[Dict]]:
    """
    去重：同一公司只保留市值最大的一个
    
    Returns:
        (去重后的股票列表, 被去重的股票信息)
    """
    # 按公司名称分组
    company_groups: Dict[str, List[Stock]] = {}
    for stock in stocks:
        base_name = _normalize_company_name(stock.name)
        if base_name not in company_groups:
            company_groups[base_name] = []
        company_groups[base_name].append(stock)
    
    # 每组只保留市值最大的
    deduplicated = []
    removed = []
    
    for base_name, group in company_groups.items():
        if len(group) == 1:
            deduplicated.append(group[0])
        else:
            # 按市值排序，取最大的
            sorted_group = sorted(group, key=lambda s: s.float_market_cap_usd, reverse=True)
            keeper = sorted_group[0]
            deduplicated.append(keeper)
            
            # 记录被去重的
            for removed_stock in sorted_group[1:]:
                removed.append({
                    "symbol": removed_stock.symbol,
                    "name": removed_stock.name,
                    "market": removed_stock.market,
                    "float_market_cap_usd": removed_stock.float_market_cap_usd,
                    "kept_symbol": keeper.symbol,
                    "reason": f"重复公司({base_name})，保留市值最大的"
                })
    
    return deduplicated, removed


def calculate_index(stocks: List[Stock]) -> Tuple[China100Index, List[Dict]]:
    """
    计算中国100指数
    
    Args:
        stocks: 所有候选股票（已过滤）
    
    Returns:
        (指数数据, 被去重的股票列表)
    """
    # 1. 去重：同一公司只保留市值最大的
    deduplicated_stocks, removed_duplicates = _deduplicate_stocks(stocks)
    
    if removed_duplicates:
        print(f"\n去重: 移除 {len(removed_duplicates)} 只重复公司")
        for r in removed_duplicates[:5]:  # 只显示前5个
            print(f"  - {r['symbol']}({r['name']}): {r['reason']} -> {r['kept_symbol']}")
    
    # 2. 按流通市值降序排列
    sorted_stocks = sorted(
        deduplicated_stocks,
        key=lambda s: s.float_market_cap_usd,
        reverse=True
    )
    
    # 3. 取前100
    top100 = sorted_stocks[:100]
    
    # 4. 计算总市值
    total_cap = sum(s.float_market_cap_usd for s in top100)
    
    # 5. 计算成分股
    constituents = []
    for rank, stock in enumerate(top100, 1):
        weight = (
            (stock.float_market_cap_usd / total_cap * 100)
            .quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
        ) if total_cap > 0 else Decimal("0")
        
        constituents.append(Constituent(
            rank=rank,
            symbol=stock.symbol,
            name=stock.name,
            market=stock.market,
            industry=stock.industry,
            price_usd=stock.price_usd,
            float_market_cap_usd=stock.float_market_cap_usd,
            weight=weight,
        ))
    
    # 6. 创建指数对象
    index = China100Index(
        calc_date=date.today(),
        base_date=date.fromisoformat(BASE_DATE),
        base_value=BASE_VALUE,
        current_value=BASE_VALUE,  # 简化：先返回基期值
        total_market_cap_usd=total_cap,
        constituents=constituents,
    )
    
    return index, removed_duplicates


def compare_with_base(
    current_index: China100Index, 
    base_index: China100Index
) -> Decimal:
    """
    计算相对于基期的变化
    
    Returns:
        当前点位（基期为1000）
    """
    if not base_index or base_index.total_market_cap_usd <= 0:
        return BASE_VALUE
    
    # 指数点位 = 基期点位 × (当前总市值 / 基期总市值)
    ratio = current_index.total_market_cap_usd / base_index.total_market_cap_usd
    current_value = BASE_VALUE * ratio
    
    return current_value.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)
