"""实时汇率获取模块"""

import os
from decimal import Decimal
from typing import Dict, Optional
import akshare as ak


class ExchangeRateProvider:
    """实时汇率提供者"""
    
    def __init__(self):
        self._cache: Dict[str, Decimal] = {}
        self._setup_proxy()
    
    def _setup_proxy(self):
        """设置代理 - 汇率接口直接连接，不走代理"""
        # 清除代理环境变量，确保直接连接
        for key in ['HTTP_PROXY', 'HTTPS_PROXY', 'http_proxy', 'https_proxy']:
            os.environ.pop(key, None)
    
    def get_rates(self) -> Dict[str, Decimal]:
        """
        获取实时汇率
        
        Returns:
            {
                "CNY_TO_USD": Decimal("0.145"),
                "HKD_TO_USD": Decimal("0.128"),
            }
        """
        try:
            # 从akshare获取实时汇率
            df = ak.fx_spot_quote()
            
            rates = {}
            
            # USD/CNY: 1美元 = ?人民币
            usd_cny_row = df[df['货币对'] == 'USD/CNY']
            if not usd_cny_row.empty:
                usd_cny = Decimal(str(usd_cny_row['买报价'].values[0]))
                rates['CNY_TO_USD'] = Decimal("1") / usd_cny
            
            # HKD/CNY: 1港币 = ?人民币
            hkd_cny_row = df[df['货币对'] == 'HKD/CNY']
            if not hkd_cny_row.empty:
                hkd_cny = Decimal(str(hkd_cny_row['买报价'].values[0]))
                rates['HKD_TO_USD'] = hkd_cny / usd_cny if usd_cny else Decimal("0.128")
            
            self._cache = rates
            return rates
            
        except Exception as e:
            print(f"获取实时汇率失败: {e}，使用上次缓存或默认值")
            if self._cache:
                return self._cache
            # 默认值（不应该走到这里，但做兜底）
            return {
                "CNY_TO_USD": Decimal("0.145"),
                "HKD_TO_USD": Decimal("0.128"),
            }
    
    def cny_to_usd(self, amount: Decimal) -> Decimal:
        """人民币转美元 - 使用缓存"""
        if not self._cache:
            self._cache = self.get_rates()
        return amount * self._cache.get('CNY_TO_USD', Decimal("0.145"))
    
    def hkd_to_usd(self, amount: Decimal) -> Decimal:
        """港币转美元 - 使用缓存"""
        if not self._cache:
            self._cache = self.get_rates()
        return amount * self._cache.get('HKD_TO_USD', Decimal("0.128"))


# 全局单例
_rate_provider: Optional[ExchangeRateProvider] = None


def get_exchange_rate_provider() -> ExchangeRateProvider:
    """获取汇率提供者单例"""
    global _rate_provider
    if _rate_provider is None:
        _rate_provider = ExchangeRateProvider()
    return _rate_provider
