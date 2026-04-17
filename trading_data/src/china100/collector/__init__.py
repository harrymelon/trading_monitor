"""数据采集模块"""

from .a_collector import AShareCollector
from .hk_collector import HKCollector
from .us_collector import USCollector

__all__ = ["AShareCollector", "HKCollector", "USCollector"]
