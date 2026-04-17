"""采集器基类"""

from decimal import Decimal
from typing import List

from china100.models import Stock
from china100.exchange_rate import get_exchange_rate_provider


class BaseCollector:
    """股票数据采集器基类"""
    
    def __init__(self):
        self.rate_provider = get_exchange_rate_provider()
    
    @staticmethod
    def to_decimal(value) -> Decimal:
        """安全转换为 Decimal"""
        if value is None:
            return Decimal("0")
        try:
            return Decimal(str(value))
        except:
            return Decimal("0")
    
    @staticmethod
    def to_int(value) -> int:
        """安全转换为 int"""
        if value is None:
            return 0
        try:
            return int(float(str(value)))
        except:
            return 0
    
    def cny_to_usd(self, amount: Decimal) -> Decimal:
        """人民币转美元（使用实时汇率）"""
        return self.rate_provider.cny_to_usd(amount)
    
    def hkd_to_usd(self, amount: Decimal) -> Decimal:
        """港币转美元（使用实时汇率）"""
        return self.rate_provider.hkd_to_usd(amount)
    
    def collect(self) -> List[Stock]:
        """采集数据，子类必须实现"""
        raise NotImplementedError
