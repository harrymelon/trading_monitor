"""港股数据采集器 - 直接连接东方财富"""

import requests
import pandas as pd
from decimal import Decimal
from typing import List

from china100.collector.base import BaseCollector
from china100.models import Stock


class HKCollector(BaseCollector):
    """港股数据采集器 - 直接使用东方财富API（不走代理）"""
    
    def __init__(self):
        super().__init__()
        # 创建session，不设置代理（直接连接）
        self.session = requests.Session()
        # 确保不走代理
        self.session.trust_env = False
    
    def collect(self) -> List[Stock]:
        """采集港股实时行情"""
        try:
            df = self._fetch_data()
            stocks = []
            
            print(f"港股原始数据: {len(df)} 只")
            
            for _, row in df.iterrows():
                try:
                    stock = self._parse(row)
                    if stock and stock.float_market_cap_usd > 0:
                        stocks.append(stock)
                except Exception as e:
                    continue
            
            print(f"港股有效数据: {len(stocks)} 只")
            return stocks
        except Exception as e:
            print(f"港股采集失败: {e}")
            import traceback
            traceback.print_exc()
            return []
    
    def _fetch_data(self) -> pd.DataFrame:
        """从东方财富获取港股数据"""
        url = "https://72.push2.eastmoney.com/api/qt/clist/get"
        params = {
            "pn": 1,
            "pz": 1000,  # 港股数量
            "po": 1,
            "np": 1,
            "fltt": 2,
            "invt": 2,
            "fid": "f20",  # 按流通市值排序
            "fs": "m:128+t:3,m:128+t:4,m:128+t:1,m:128+t:2",  # 港股
            "fields": "f12,f14,f2,f20,f21,f33,f44,f45,f103",
        }
        
        resp = self.session.get(url, params=params, timeout=60)
        data = resp.json()
        
        if not data.get('data') or not data['data'].get('diff'):
            return pd.DataFrame()
        
        items = data['data']['diff']
        
        # 转换为DataFrame
        records = []
        for item in items:
            records.append({
                "代码": item.get("f12", ""),
                "名称": item.get("f14", ""),
                "最新价": item.get("f2", 0),
                "流通市值": item.get("f20", 0),
                "所属行业": item.get("f103", ""),
            })
        
        return pd.DataFrame(records)
    
    def _parse(self, row) -> Stock:
        """解析单只股票"""
        symbol = str(row.get("代码", "")).strip()
        name = str(row.get("名称", "")).strip()
        
        if not symbol or not name:
            return None
        
        # 价格（港币）
        price = self.to_decimal(row.get("最新价", 0))
        
        # 流通市值（港币）
        float_cap_hkd = self.to_decimal(row.get("流通市值", 0))
        
        # 行业
        industry = str(row.get("所属行业", "")).strip()
        if "," in industry:
            industry = industry.split(",")[0]
        
        # 转换为美元（使用实时汇率）
        price_usd = self.hkd_to_usd(price)
        float_cap_usd = self.hkd_to_usd(float_cap_hkd)
        
        return Stock(
            symbol=symbol,
            name=name,
            market="hk",
            price=price,
            price_usd=price_usd,
            currency="HKD",
            float_shares=0,
            float_market_cap_usd=float_cap_usd,
            industry=industry,
        )
