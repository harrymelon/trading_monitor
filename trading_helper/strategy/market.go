package strategy

import (
	"math"
	"time"
	"trading_helper/external"
	"trading_helper/model"
)

// chinaTimezone 中国时区（东八区）
var chinaTimezone = time.FixedZone("Asia/Shanghai", 8*60*60)

// getChinaTime 获取中国时区的当前时间
func getChinaTime() time.Time {
	return time.Now().In(chinaTimezone)
}

// isWeekendOrMonday 检查今天是否是周日或周一（非币安策略不触发）
func isWeekendOrMonday() bool {
	now := getChinaTime()
	weekday := now.Weekday()
	// Sunday = 0, Monday = 1
	return weekday == time.Sunday || weekday == time.Monday
}

// MarketStrategy 市场策略接口 - 统一处理不同市场的计算逻辑
type MarketStrategy interface {
	// 计算最新日环比涨跌幅（保留正负号）
	CalculateLatestChange(previous, latest model.KLine) float64
	// 计算历史平均涨跌幅（使用绝对值的平均）
	CalculateAverageChange(history []model.KLine) float64
	// 获取最新交易日期
	GetLatestTradeDate(symbol string) string
	// 检查时间触发条件
	CanTriggerTime(latestTradeDate string) (bool, string)
}

// DomesticFuturesStrategy 国内期货策略
type DomesticFuturesStrategy struct{}

// CalculateLatestChange 国内期货: (今日收盘 - 昨日结算) / 昨日结算 * 100
func (s *DomesticFuturesStrategy) CalculateLatestChange(previous, latest model.KLine) float64 {
	prevSettle := previous.Settle
	if prevSettle <= 0 {
		prevSettle = previous.Close
	}
	return changePercent(prevSettle, latest.Close)
}

// CalculateAverageChange 计算历史平均涨跌幅（使用绝对值）
func (s *DomesticFuturesStrategy) CalculateAverageChange(history []model.KLine) float64 {
	return averageChange(history, true)
}

// GetLatestTradeDate 从 TradingData 获取最新交易日期
func (s *DomesticFuturesStrategy) GetLatestTradeDate(symbol string) string {
	resp, err := external.GetFuturesSinaTradingData(symbol)
	if err == nil && len(resp.Data) > 0 {
		return resp.Data[len(resp.Data)-1].Date
	}
	return ""
}

// CanTriggerTime 检查时间触发条件：非币安策略在周日和周一不触发
func (s *DomesticFuturesStrategy) CanTriggerTime(latestTradeDate string) (bool, string) {
	// 周日和周一不触发
	if isWeekendOrMonday() {
		return false, "周日和周一不触发"
	}
	return true, ""
}

// CryptoStrategy 加密货币策略
type CryptoStrategy struct{}

func (s *CryptoStrategy) CalculateLatestChange(previous, latest model.KLine) float64 {
	// 加密货币: (今日收盘 - 昨日收盘) / 昨日收盘 * 100
	return changePercent(previous.Close, latest.Close)
}

func (s *CryptoStrategy) CalculateAverageChange(history []model.KLine) float64 {
	return averageChange(history, false)
}

func (s *CryptoStrategy) GetLatestTradeDate(symbol string) string {
	// 加密货币使用当前日期
	return getChinaTime().Format("2006-01-02")
}

func (s *CryptoStrategy) CanTriggerTime(latestTradeDate string) (bool, string) {
	// 加密货币每天都可以触发
	return true, ""
}

// AShareStrategy A股策略（如创业板指）
type AShareStrategy struct{}

func (s *AShareStrategy) CalculateLatestChange(previous, latest model.KLine) float64 {
	// A股: (今日收盘 - 昨日收盘) / 昨日收盘 * 100
	return changePercent(previous.Close, latest.Close)
}

func (s *AShareStrategy) CalculateAverageChange(history []model.KLine) float64 {
	// A股使用收盘价计算，不使用结算价
	return averageChange(history, false)
}

func (s *AShareStrategy) GetLatestTradeDate(symbol string) string {
	// A股从 stocks/sina 获取日期
	resp, err := external.GetStocksSinaTradingData(symbol)
	if err == nil && len(resp.Data) > 0 {
		return resp.Data[len(resp.Data)-1].Date
	}
	return ""
}

func (s *AShareStrategy) CanTriggerTime(latestTradeDate string) (bool, string) {
	// 周日和周一不触发
	if isWeekendOrMonday() {
		return false, "周日和周一不触发"
	}
	return true, ""
}

// USStockStrategy 美股策略（如纳斯达克100）
type USStockStrategy struct{}

func (s *USStockStrategy) CalculateLatestChange(previous, latest model.KLine) float64 {
	// 美股: (今日收盘 - 昨日收盘) / 昨日收盘 * 100
	return changePercent(previous.Close, latest.Close)
}

func (s *USStockStrategy) CalculateAverageChange(history []model.KLine) float64 {
	return averageChange(history, false)
}

func (s *USStockStrategy) GetLatestTradeDate(symbol string) string {
	// 美股从 stocks_us/sina 获取日期
	resp, err := external.GetStocksUSSinaTradingData(symbol)
	if err == nil && len(resp.Data) > 0 {
		return resp.Data[len(resp.Data)-1].Date
	}
	return ""
}

func (s *USStockStrategy) CanTriggerTime(latestTradeDate string) (bool, string) {
	// 周日和周一不触发（美股虽然是T+0，但按中国时间周日周一不触发）
	if isWeekendOrMonday() {
		return false, "周日和周一不触发"
	}
	return true, ""
}

// GetMarketStrategy 根据数据源获取对应的市场策略
func GetMarketStrategy(source string) MarketStrategy {
	switch source {
	case "trading_data_futures_sina":
		return &DomesticFuturesStrategy{}
	case "binance_futures":
		return &CryptoStrategy{}
	case "stocks_sina":
		return &AShareStrategy{}
	case "stocks_us_sina":
		return &USStockStrategy{}
	default:
		return &CryptoStrategy{}
	}
}

// changePercent 计算百分比变化（保留正负号）
func changePercent(previous, current float64) float64 {
	if previous <= 0 {
		return 0
	}
	return (current - previous) / previous * 100
}

// averageChange 计算日环比涨跌幅均值
// isDomestic: 是否是国内期货（使用结算价）
// 注意：均值使用绝对值计算，表示平均波动幅度
func averageChange(klines []model.KLine, isDomestic bool) float64 {
	if len(klines) < 2 {
		return 0
	}
	var sum float64
	var count float64
	// 从第二条开始计算，每条与前一日比较
	for i := 1; i < len(klines); i++ {
		var prevPrice, currPrice float64
		if isDomestic {
			// 国内期货: 昨结算 vs 今收盘
			prevPrice = klines[i-1].Settle
			if prevPrice <= 0 {
				prevPrice = klines[i-1].Close
			}
			currPrice = klines[i].Close
		} else {
			// 其他: 昨收盘 vs 今收盘
			prevPrice = klines[i-1].Close
			currPrice = klines[i].Close
		}

		if prevPrice <= 0 {
			continue
		}
		// 均值计算使用绝对值，表示平均波动幅度
		change := math.Abs((currPrice - prevPrice) / prevPrice * 100)
		sum += change
		count++
	}
	if count == 0 {
		return 0
	}
	return sum / count
}

// parseDate 解析日期字符串，兼容多种格式
// 支持: 2006-01-02 或 2006-01-02T00:00:00.000
func parseDate(dateStr string) (time.Time, error) {
	// 尝试解析带时间戳的格式
	if len(dateStr) > 10 {
		return time.Parse("2006-01-02T15:04:05.000", dateStr)
	}
	// 解析简单日期格式
	return time.Parse("2006-01-02", dateStr)
}

