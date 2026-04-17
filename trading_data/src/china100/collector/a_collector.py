"""A股数据采集器 - 直接连接东方财富"""

import requests
import pandas as pd
from decimal import Decimal
from typing import List

from china100.collector.base import BaseCollector
from china100.models import Stock


class AShareCollector(BaseCollector):
    """A股数据采集器 - 直接连接（不走代理）"""
    
    def __init__(self):
        super().__init__()
        self.session = requests.Session()
        self.session.trust_env = False  # 不走代理
    
    def collect(self) -> List[Stock]:
        """采集A股实时行情"""
        try:
            df = self._fetch_data()
            stocks = []
            
            print(f"A股原始数据: {len(df)} 只")
            
            for _, row in df.iterrows():
                try:
                    stock = self._parse(row)
                    if stock and stock.float_market_cap_usd > 0:
                        stocks.append(stock)
                except:
                    continue
            
            print(f"A股有效数据: {len(stocks)} 只")
            return stocks
        except Exception as e:
            print(f"A股采集失败: {e}")
            return []
    
    def _fetch_data(self) -> pd.DataFrame:
        """从东方财富获取A股数据"""
        url = "https://82.push2.eastmoney.com/api/qt/clist/get"
        params = {
            "pn": 1,
            "pz": 5000,
            "po": 1,
            "np": 1,
            "fltt": 2,
            "invt": 2,
            "fid": "f20",
            "fs": "m:0+t:6,m:0+t:13,m:1+t:2,m:1+t:23",
            "fields": "f12,f14,f2,f20,f103",
        }
        
        resp = self.session.get(url, params=params, timeout=60)
        data = resp.json()
        
        if not data.get('data') or not data['data'].get('diff'):
            return pd.DataFrame()
        
        items = data['data']['diff']
        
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
        
        price = self.to_decimal(row.get("最新价", 0))
        float_cap_cny = self.to_decimal(row.get("流通市值", 0))
        industry = str(row.get("所属行业", "")).strip()
        if "," in industry:
            industry = industry.split(",")[0]
        
        price_usd = self.cny_to_usd(price)
        float_cap_usd = self.cny_to_usd(float_cap_cny)
        
        return Stock(
            symbol=symbol,
            name=name,
            market="cn",
            price=price,
            price_usd=price_usd,
            currency="CNY",
            float_shares=0,
            float_market_cap_usd=float_cap_usd,
            industry=industry,
        )
