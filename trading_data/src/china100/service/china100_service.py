"""中国100指数服务"""

import json
import os
from datetime import date, datetime, timedelta
from decimal import Decimal, ROUND_HALF_UP
from pathlib import Path
from typing import Dict, List, Optional, Any

from china100.collector import AShareCollector, HKCollector, USCollector
from china100.filters import filter_stocks
from china100.calculator import calculate_index
from china100.models import Stock, China100Index
from china100.config import BASE_DATE, BASE_VALUE


class China100Service:
    """中国100指数服务"""
    
    def __init__(self, data_dir: str = None):
        """
        Args:
            data_dir: 数据存储目录，默认项目根目录下的 data/china100
        """
        if data_dir is None:
            project_root = Path(__file__).parent.parent.parent.parent
            data_dir = project_root / "data" / "china100"
        
        self.data_dir = Path(data_dir)
        self.data_dir.mkdir(parents=True, exist_ok=True)
        
        # 快照文件
        self.snapshot_file = self.data_dir / "china100_latest.json"
        
        # 初始化采集器
        self.a_collector = AShareCollector()
        self.hk_collector = HKCollector()
        self.us_collector = USCollector()
        
        # 缓存数据
        self._cached_index: Optional[China100Index] = None
        self._cached_date: Optional[date] = None
    
    def get_constituents(self, force_refresh: bool = False) -> Dict[str, Any]:
        """
        获取中国100指数成分股
        
        Args:
            force_refresh: 是否强制刷新（重新采集）
        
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
                            "industry": "科技",
                            "price_usd": 45.50,
                            "float_market_cap_usd": "350B",
                            "weight": 12.5
                        },
                        ...
                    ]
                }
            }
        """
        # 检查是否需要重新采集
        if not force_refresh and self._is_cache_valid():
            print("使用缓存数据...")
            return self._load_from_cache()
        
        # 重新采集并计算
        return self._recalculate()
    
    def get_top_constituents(self, top_n: int = 20) -> Dict[str, Any]:
        """获取前N只成分股"""
        result = self.get_constituents()
        all_constituents = result["data"]["constituents"]
        
        result["data"]["constituents"] = all_constituents[:top_n]
        result["data"]["constituent_count"] = min(top_n, len(all_constituents))
        
        return result
    
    def get_market_distribution(self) -> Dict[str, Any]:
        """获取市场分布和行业分布"""
        result = self.get_constituents()
        constituents = result["data"]["constituents"]
        
        # 按市场统计
        by_market = {}
        for c in constituents:
            market = c["market"]
            if market not in by_market:
                by_market[market] = {"count": 0, "weight": Decimal("0")}
            by_market[market]["count"] += 1
            by_market[market]["weight"] += Decimal(str(c["weight"]))
        
        # 按行业统计
        by_industry = {}
        for c in constituents:
            industry = c["industry"] or "其他"
            if industry not in by_industry:
                by_industry[industry] = {"count": 0, "weight": Decimal("0")}
            by_industry[industry]["count"] += 1
            by_industry[industry]["weight"] += Decimal(str(c["weight"]))
        
        # 格式化
        return {
            "status": "ok",
            "data": {
                "calc_date": result["data"]["calc_date"],
                "by_market": {
                    k: {
                        "count": v["count"],
                        "weight": float(v["weight"].quantize(Decimal("0.01"), rounding=ROUND_HALF_UP))
                    }
                    for k, v in sorted(by_market.items(), key=lambda x: x[1]["weight"], reverse=True)
                },
                "by_industry": {
                    k: {
                        "count": v["count"],
                        "weight": float(v["weight"].quantize(Decimal("0.01"), rounding=ROUND_HALF_UP))
                    }
                    for k, v in sorted(by_industry.items(), key=lambda x: x[1]["weight"], reverse=True)[:10]
                }
            }
        }
    
    def recalculate(self) -> Dict[str, Any]:
        """手动触发重新计算"""
        print("手动触发重新计算...")
        return self._recalculate()
    
    def get_excluded_stocks(self) -> Dict[str, Any]:
        """获取被排除的股票列表（金融类、低市值等）"""
        # 重新采集一次，收集排除信息
        stocks = self._collect_all()
        
        excluded = {
            "financial": [],
            "low_market_cap": [],
        }
        
        for stock in stocks:
            # 检查是否是金融类
            from china100.filters import is_financial
            if is_financial(stock):
                excluded["financial"].append({
                    "symbol": stock.symbol,
                    "name": stock.name,
                    "market": stock.market,
                    "float_market_cap_usd": self._format_market_cap(stock.float_market_cap_usd),
                    "reason": "金融类公司"
                })
            # 检查市值
            elif stock.float_market_cap_usd <= 0:
                excluded["low_market_cap"].append({
                    "symbol": stock.symbol,
                    "name": stock.name,
                    "market": stock.market,
                    "reason": "无市值数据"
                })
        
        return {
            "status": "ok",
            "data": excluded
        }
    
    def _is_cache_valid(self) -> bool:
        """检查缓存是否有效（当天数据）"""
        if not self.snapshot_file.exists():
            return False
        
        try:
            with open(self.snapshot_file, "r", encoding="utf-8") as f:
                data = json.load(f)
            
            calc_date = data.get("data", {}).get("calc_date", "")
            today = date.today().isoformat()
            
            return calc_date == today
        except:
            return False
    
    def _load_from_cache(self) -> Dict[str, Any]:
        """从缓存文件加载"""
        with open(self.snapshot_file, "r", encoding="utf-8") as f:
            return json.load(f)
    
    def _recalculate(self) -> Dict[str, Any]:
        """重新采集并计算"""
        print("\n" + "="*50)
        print("开始重新计算中国100指数")
        print("="*50)
        
        # 1. 采集所有数据
        stocks = self._collect_all()
        
        # 2. 记录被排除的金融类公司
        excluded = self._get_excluded_financial(stocks)
        
        # 3. 过滤（排除金融股+低市值）
        filtered = filter_stocks(stocks)
        print(f"\n过滤后候选池: {len(filtered)} 只")
        
        # 4. 计算指数（包含去重）
        index, removed_duplicates = calculate_index(filtered)
        
        # 5. 保存结果
        result = self._format_result(index, excluded, removed_duplicates)
        self._save_snapshot(result)
        
        print("\n" + "="*50)
        print(f"计算完成！共 {len(index.constituents)} 只成分股")
        print(f"总市值: {self._format_market_cap(index.total_market_cap_usd)}")
        print("="*50)
        
        return result
    
    def _collect_all(self) -> List[Stock]:
        """采集所有市场数据"""
        stocks = []
        
        print("\n【1/3】正在采集 A 股数据...")
        a_stocks = self.a_collector.collect()
        print(f"  -> A股: {len(a_stocks)} 只")
        stocks.extend(a_stocks)
        
        print("\n【2/3】正在采集港股数据...")
        hk_stocks = self.hk_collector.collect()
        print(f"  -> 港股: {len(hk_stocks)} 只")
        stocks.extend(hk_stocks)
        
        print("\n【3/3】正在采集中概股数据...")
        us_stocks = self.us_collector.collect()
        print(f"  -> 美股: {len(us_stocks)} 只")
        stocks.extend(us_stocks)
        
        print(f"\n总计: {len(stocks)} 只")
        return stocks
    
    def _get_excluded_financial(self, stocks: List[Stock]) -> List[Dict]:
        """获取被排除的金融类公司"""
        from china100.filters import is_financial
        
        excluded = []
        for stock in stocks:
            if is_financial(stock):
                excluded.append({
                    "symbol": stock.symbol,
                    "name": stock.name,
                    "market": stock.market,
                    "float_market_cap_usd": self._format_market_cap(stock.float_market_cap_usd),
                    "industry": stock.industry,
                    "reason": "金融类公司"
                })
        
        return excluded
    
    def _format_result(self, index: China100Index, excluded: List[Dict], removed_duplicates: List[Dict] = None) -> Dict[str, Any]:
        """格式化结果为字典"""
        # 格式化被去重的股票（只保留必要字段）
        formatted_duplicates = []
        if removed_duplicates:
            for d in removed_duplicates:
                formatted_duplicates.append({
                    "symbol": d["symbol"],
                    "name": d["name"],
                    "market": d["market"],
                    "float_market_cap_usd": self._format_market_cap(d["float_market_cap_usd"]),
                    "kept_symbol": d["kept_symbol"],
                    "reason": d["reason"],
                })
        
        return {
            "status": "ok",
            "data": {
                "calc_date": index.calc_date.isoformat(),
                "total_market_cap_usd": self._format_market_cap(index.total_market_cap_usd),
                "constituent_count": len(index.constituents),
                "excluded_financial": excluded,
                "excluded_duplicates": formatted_duplicates,
                "constituents": [
                    {
                        "rank": c.rank,
                        "symbol": c.symbol,
                        "name": c.name,
                        "market": c.market,
                        "industry": c.industry,
                        "price_usd": float(c.price_usd.quantize(Decimal("0.01"), rounding=ROUND_HALF_UP)),
                        "float_market_cap_usd": self._format_market_cap(c.float_market_cap_usd),
                        "weight": float(c.weight),
                    }
                    for c in index.constituents
                ]
            }
        }
    
    def _save_snapshot(self, result: Dict[str, Any]):
        """保存快照到文件"""
        with open(self.snapshot_file, "w", encoding="utf-8") as f:
            json.dump(result, f, ensure_ascii=False, indent=2)
        
        print(f"\n快照已保存: {self.snapshot_file}")
    
    @staticmethod
    def _format_market_cap(cap: Decimal) -> str:
        """
        格式化市值显示
        350000000000 -> "350B"
        1500000000 -> "1.5B"
        50000000 -> "50M"
        """
        cap_val = float(cap)
        if cap_val >= 1e12:
            return f"{cap_val/1e12:.2f}T"
        elif cap_val >= 1e9:
            return f"{cap_val/1e9:.1f}B"
        elif cap_val >= 1e6:
            return f"{cap_val/1e6:.1f}M"
        else:
            return f"{cap_val:.0f}"


# 单例
_service: Optional[China100Service] = None


def get_service() -> China100Service:
    """获取服务单例"""
    global _service
    if _service is None:
        _service = China100Service()
    return _service
