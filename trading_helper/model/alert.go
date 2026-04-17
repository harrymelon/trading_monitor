package model

type AlertCronjobData struct {
	TimeData *AlertConfig
	Bybit    []BybitAnnouncement
	Binance  []FuturesSymbol
	Alpha    []AlphaSymbol
}

type Coin struct {
	Symbol      string
	Cex         string
	OnboardTime int64
}
