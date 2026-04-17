package model

type SpecialKLinesConfig struct {
	Rules []SpecialKLineRule `json:"rules"`
}

type SpecialKLineRule struct {
	Source           string  `json:"source"`
	Symbol           string  `json:"symbol"`
	Name             string  `json:"name"`
	Interval         string  `json:"interval"`
	LookbackDays     int     `json:"lookback_days"`
	ChangeMultiplier float64 `json:"change_multiplier"`
	ChangeThreshold  float64 `json:"change_threshold"`
	VolumeMultiplier float64 `json:"volume_multiplier"`
	VolumeThreshold  float64 `json:"volume_threshold"`
	Enabled          bool    `json:"enabled"`
}

type KLineQuery struct {
	Symbol   string
	Interval string
	Limit    int
}

type KLine struct {
	OpenTime  int64
	CloseTime int64
	Open      float64
	Close     float64
	Settle    float64 // 结算价（国内期货使用）
	Volume    float64
}
