package external

import (
	"fmt"
	"trading_helper/model"
)

// KLineSource 抽象不同行情源,对上暴露统一业务结构 (model.KLine)。
// 实现者负责屏蔽协议细节(URL / 参数 / 字段名)。
type KLineSource interface {
	Name() string
	GetKLines(query *model.KLineQuery) ([]model.KLine, error)
}

// SourceRegistry 行情源注册表 — Source 标识 → 实现。
// L2 用例按 rule.Source 查这张表,不直接耦合具体实现。
func SourceRegistry() map[string]KLineSource {
	return map[string]KLineSource{
		"binance_futures":           &BinanceFuturesSource{},
		"trading_data_futures_sina": &TradingDataFuturesSinaSource{},
		"stocks_sina":               &StocksSinaSource{},
		"stocks_us_sina":            &StocksUSSinaSource{},
	}
}

// === 实现 ===

type BinanceFuturesSource struct{}

func (s *BinanceFuturesSource) Name() string { return "binance_futures" }

func (s *BinanceFuturesSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	return GetKLinesBnList(query.Symbol, query.Interval, query.Limit)
}

type TradingDataFuturesSinaSource struct{}

func (s *TradingDataFuturesSinaSource) Name() string { return "trading_data_futures_sina" }

func (s *TradingDataFuturesSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := GetFuturesSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		// 国内期货使用结算价(settle)作为计算基准;若结算价为 0 退回收盘价
		price := item.Settle
		if price <= 0 {
			price = item.Close
		}
		result = append(result, model.KLine{
			Date:   item.Date,
			Open:   item.Open,
			Close:  item.Close,
			Settle: price,
			Volume: float64(item.Volume),
		})
	}
	return result, nil
}

type StocksSinaSource struct{}

func (s *StocksSinaSource) Name() string { return "stocks_sina" }

func (s *StocksSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := GetStocksSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		// A股无结算价概念,Settle 沿用收盘价以兼容下游通用计算
		result = append(result, model.KLine{
			Date:   item.Date,
			Open:   item.Open,
			Close:  item.Close,
			Settle: item.Close,
			Volume: float64(item.Volume),
		})
	}
	return result, nil
}

type StocksUSSinaSource struct{}

func (s *StocksUSSinaSource) Name() string { return "stocks_us_sina" }

func (s *StocksUSSinaSource) GetKLines(query *model.KLineQuery) ([]model.KLine, error) {
	resp, err := GetStocksUSSinaTradingData(query.Symbol)
	if err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("无K线数据")
	}

	data := resp.Data
	if query.Limit > 0 && len(data) > query.Limit {
		data = data[len(data)-query.Limit:]
	}

	result := make([]model.KLine, 0, len(data))
	for _, item := range data {
		result = append(result, model.KLine{
			Date:   item.Date,
			Open:   item.Open,
			Close:  item.Close,
			Settle: item.Close,
			Volume: float64(item.Volume),
		})
	}
	return result, nil
}
