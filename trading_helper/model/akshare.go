package model

type TradingDataFuturesSinaResp struct {
	Status string                        `json:"status"`
	Data   []TradingDataFuturesSinaKLine `json:"data"`
}

type TradingDataFuturesSinaKLine struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	Hold   int64   `json:"hold"`
	Settle float64 `json:"settle"`
}
