"""美股中概股数据采集器 - 使用 yfinance + 缓存备用"""

import json
import time
from decimal import Decimal
from typing import List, Dict
from datetime import datetime, date
from pathlib import Path

import yfinance as yf

from china100.collector.base import BaseCollector
from china100.models import Stock
from china100.config import US_CHINESE_STOCKS


class USCollector(BaseCollector):
    """美股中概股数据采集器 - yfinance + 本地缓存备用"""
    
    CACHE_FILE = None  # 将在__init__中设置
    
    def __init__(self, symbols: Dict[str, str] = None, data_dir: str = None):
        super().__init__()
        self.symbols = symbols or US_CHINESE_STOCKS
        self.min_market_cap = 10_000_000_000  # 100亿美元
        
        # 设置缓存文件路径
        if data_dir is None:
            project_root = Path(__file__).parent.parent.parent.parent
            data_dir = project_root / "data" / "china100"
        self.data_dir = Path(data_dir)
        self.cache_file = self.data_dir / "us_stocks_cache.json"
    
    def collect(self) -> List[Stock]:
        """采集美股中概股数据（带缓存备用）"""
        stocks = []
        
        print(f"开始采集美股中概股数据，候选池共 {len(self.symbols)} 只...")
        print(f"数据时间: 美股上一交易日收盘数据")
        
        # 尝试实时获取
        try:
            stocks = self._collect_realtime()
            if stocks:
                print(f"\n✓ 实时采集成功: {len(stocks)} 只")
                # 保存到缓存
                self._save_cache(stocks)
                return stocks
        except Exception as e:
            print(f"  实时采集失败: {e}")
        
        # 如果实时获取失败，使用缓存
        print("\n  回退到缓存数据...")
        stocks = self._load_cache()
        
        if stocks:
            cache_date = self._get_cache_date()
            print(f"✓ 使用缓存数据 ({cache_date}): {len(stocks)} 只")
            return stocks
        else:
            print("✗ 无可用数据")
            return []
    
    def _collect_realtime(self) -> List[Stock]:
        """尝试实时采集"""
        stocks = []
        excluded = []
        
        # 使用批量下载获取前20只（主要的大市值股票）
        symbol_list = list(self.symbols.keys())[:20]  # 只尝试头部股票
        
        print("  尝试批量下载...")
        try:
            tickers = yf.Tickers(" ".join(symbol_list))
            
            for symbol in list(tickers.tickers.keys()):
                try:
                    name = self.symbols.get(symbol, symbol)
                    stock = self._parse_ticker(tickers.tickers[symbol], symbol, name)
                    
                    if stock:
                        if stock.float_market_cap_usd >= self.min_market_cap:
                            stocks.append(stock)
                            print(f"  ✓ {symbol} ({name}): {self._format_market_cap(stock.float_market_cap_usd)}")
                        else:
                            excluded.append((symbol, name, stock.float_market_cap_usd))
                            print(f"  ✗ {symbol} ({name}): {self._format_market_cap(stock.float_market_cap_usd)} - 低于100亿")
                except Exception as e:
                    print(f"  ✗ {symbol}: {e}")
                    
        except Exception as e:
            print(f"  批量下载失败: {e}")
            raise  # 向上传递，让外层处理
        
        return stocks
    
    def _parse_ticker(self, ticker, symbol: str, name: str) -> Stock:
        """从Ticker对象解析数据"""
        info = ticker.info
        
        current_price = info.get('currentPrice') or info.get('regularMarketPrice') or 0
        market_cap = info.get('marketCap', 0)
        
        # 尝试fast_info
        if not market_cap:
            try:
                fast = ticker.fast_info
                market_cap = fast.market_cap
                if not current_price:
                    current_price = fast.last_price
            except:
                pass
        
        float_shares = info.get('floatShares') or info.get('sharesOutstanding') or 0
        industry = info.get('industry', '') or info.get('sector', '')
        
        return Stock(
            symbol=symbol,
            name=name,
            market="us",
            price=self.to_decimal(current_price),
            price_usd=self.to_decimal(current_price),
            currency="USD",
            float_shares=int(float_shares) if float_shares else 0,
            float_market_cap_usd=self.to_decimal(market_cap),
            industry=self._map_industry(industry),
        )
    
    def _save_cache(self, stocks: List[Stock]):
        """保存到缓存文件"""
        cache_data = {
            "update_date": date.today().isoformat(),
            "source": "yfinance",
            "stocks": [
                {
                    "symbol": s.symbol,
                    "name": s.name,
                    "market": s.market,
                    "price_usd": float(s.price_usd),
                    "float_market_cap_usd": float(s.float_market_cap_usd),
                    "industry": s.industry,
                }
                for s in stocks
            ]
        }
        
        with open(self.cache_file, "w", encoding="utf-8") as f:
            json.dump(cache_data, f, ensure_ascii=False, indent=2)
    
    def _load_cache(self) -> List[Stock]:
        """从缓存文件加载"""
        if not self.cache_file.exists():
            return []
        
        try:
            with open(self.cache_file, "r", encoding="utf-8") as f:
                cache_data = json.load(f)
            
            stocks = []
            for item in cache_data.get("stocks", []):
                stocks.append(Stock(
                    symbol=item["symbol"],
                    name=item["name"],
                    market=item["market"],
                    price=Decimal(str(item["price_usd"])),
                    price_usd=Decimal(str(item["price_usd"])),
                    currency="USD",
                    float_shares=0,
                    float_market_cap_usd=Decimal(str(item["float_market_cap_usd"])),
                    industry=item.get("industry", ""),
                ))
            
            return stocks
        except Exception as e:
            print(f"  加载缓存失败: {e}")
            return []
    
    def _get_cache_date(self) -> str:
        """获取缓存日期"""
        try:
            with open(self.cache_file, "r", encoding="utf-8") as f:
                cache_data = json.load(f)
            return cache_data.get("update_date", "unknown")
        except:
            return "unknown"
    
    def _map_industry(self, industry_en: str) -> str:
        """英文行业映射到中文"""
        mapping = {
            "Internet Retail": "互联网零售",
            "Software": "软件",
            "Semiconductors": "半导体",
            "Semiconductor Equipment & Materials": "半导体",
            "Auto Manufacturers": "汽车制造",
            "Restaurants": "餐饮",
            "Lodging": "酒店",
            "Airlines": "航空",
            "Oil & Gas": "能源",
            "Telecom": "电信",
            "Entertainment": "娱乐",
            "Media": "媒体",
            "Biotechnology": "生物科技",
            "Pharmaceuticals": "制药",
            "Financial": "金融",
            "Capital Markets": "金融市场",
            "Integrated Freight & Logistics": "物流",
            "Real Estate Services": "房地产服务",
            "Travel Services": "旅行服务",
            "Internet Content & Information": "互联网",
            "Consumer Cyclical": "消费周期",
            "Technology": "科技",
        }
        for en, cn in mapping.items():
            if en.lower() in industry_en.lower():
                return cn
        return industry_en if industry_en else "其他"
    
    @staticmethod
    def _format_market_cap(cap: Decimal) -> str:
        """格式化市值"""
        cap_b = float(cap) / 1e9
        if cap_b >= 1000:
            return f"{cap_b/1000:.2f}T"
        return f"{cap_b:.1f}B"
