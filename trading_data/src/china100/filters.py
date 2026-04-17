"""过滤器"""

from typing import List

from china100.models import Stock
from china100.config import FINANCIAL_KEYWORDS


def is_financial(stock: Stock) -> bool:
    """判断是否为金融股"""
    text = f"{stock.name} {stock.industry}".upper()
    
    for keyword in FINANCIAL_KEYWORDS:
        if keyword.upper() in text:
            return True
    
    return False


def filter_stocks(stocks: List[Stock]) -> List[Stock]:
    """
    过滤股票：
    1. 排除金融股
    2. 排除市值为0的
    """
    result = []
    
    for stock in stocks:
        # 排除金融股
        if is_financial(stock):
            stock.is_financial = True
            continue
        
        # 排除无市值的
        if stock.float_market_cap_usd <= 0:
            continue
        
        stock.is_financial = False
        result.append(stock)
    
    return result
