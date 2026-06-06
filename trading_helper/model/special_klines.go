package model

type SpecialKLinesConfig struct {
	Rules []SpecialKLineRule `json:"rules"`
}

// SpecialKLineRule 一条标的的监控规则。
// 阈值与倍率不在这里 — 是产品语义,钉在代码里(见 service 内部)。
type SpecialKLineRule struct {
	Source       string `json:"source"`
	Symbol       string `json:"symbol"`
	Name         string `json:"name"`
	Interval     string `json:"interval"`
	LookbackDays int    `json:"lookback_days"`
	Enabled      bool   `json:"enabled"`
}

type KLineQuery struct {
	Symbol   string
	Interval string
	Limit    int
}

type KLine struct {
	Date      string  `json:"date,omitempty"`
	OpenTime  int64   `json:"open_time,omitempty"`
	CloseTime int64   `json:"close_time,omitempty"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	Settle    float64 `json:"settle"` // 结算价（国内期货使用）
	Volume    float64 `json:"volume"`
}

type SpecialKLineNotificationPayload struct {
	MsgType string `json:"msg_type"`
	Content struct {
		Text string `json:"text"`
	} `json:"content"`
}

// SpecialKLineAlertReq /alert/special/kline 请求体。
// Mode 为 "weekly" 时跑周报告,其它(含空)跑日告警。
type SpecialKLineAlertReq struct {
	Mode string `json:"mode"`
}

// === Daily 模式 ===

type SpecialKLineAlertResp struct {
	RulesTotal  int                       `json:"rules_total"`
	ActiveRules int                       `json:"active_rules"`
	Results     []SpecialKLineAlertResult `json:"results"`
	Errors      []SpecialKLineAlertError  `json:"errors"`
}

type SpecialKLineAlertResult struct {
	Rule            SpecialKLineRule                 `json:"rule"`
	Source          string                           `json:"source,omitempty"`
	Interval        string                           `json:"interval,omitempty"`
	LookbackDays    int                              `json:"lookback_days,omitempty"`
	Previous        KLine                            `json:"previous"`
	Latest          KLine                            `json:"latest"`
	LatestTradeDate string                           `json:"latest_trade_date,omitempty"`
	CompareStart    string                           `json:"compare_start,omitempty"`
	CompareEnd      string                           `json:"compare_end,omitempty"`
	AvgChange       float64                          `json:"avg_change"`
	AvgVolume       float64                          `json:"avg_volume"`
	LatestChange    float64                          `json:"latest_change"`
	LatestVolume    float64                          `json:"latest_volume"`
	ChangeReason    string                           `json:"change_reason,omitempty"`
	VolumeReason    string                           `json:"volume_reason,omitempty"`
	Triggered       bool                             `json:"triggered"`
	SkippedReason   string                           `json:"skipped_reason,omitempty"`
	Message         string                           `json:"message,omitempty"`
	Payload         *SpecialKLineNotificationPayload `json:"payload,omitempty"`
}

type SpecialKLineAlertError struct {
	Rule  SpecialKLineRule `json:"rule"`
	Error string           `json:"error"`
}

// === Weekly 模式 ===

type SpecialKLineWeeklyResp struct {
	RulesTotal  int                      `json:"rules_total"`
	ActiveRules int                      `json:"active_rules"`
	WeekStart   string                   `json:"week_start,omitempty"`
	WeekEnd     string                   `json:"week_end,omitempty"`
	Items       []SpecialKLineWeeklyItem `json:"items"`
	Errors      []SpecialKLineAlertError `json:"errors"`
	MessageSent bool                     `json:"message_sent"`
	Message     string                   `json:"message,omitempty"`
}

// SpecialKLineWeeklyItem 一条标的的周聚合结果。
// WeekChange 保留涨跌方向;AvgChange 使用 ABS 均值表示历史波动水平。
type SpecialKLineWeeklyItem struct {
	Rule          SpecialKLineRule `json:"rule"`
	Source        string           `json:"source,omitempty"`
	WeekStart     string           `json:"week_start,omitempty"`
	WeekEnd       string           `json:"week_end,omitempty"`
	LatestClose   float64          `json:"latest_close"`
	LatestSettle  float64          `json:"latest_settle,omitempty"`
	WeekChange    float64          `json:"week_change"` // (close - prev_week_close) / prev_week_close * 100
	WeekVolume    float64          `json:"week_volume"` // sum of daily volumes in current week
	AvgChange     float64          `json:"avg_change"`  // 12-周 ABS 涨跌幅均值
	AvgVolume     float64          `json:"avg_volume"`  // 12-周成交量均值
	BaselineN     int              `json:"baseline_n"`  // 实际参与均值的周数
	SkippedReason string           `json:"skipped_reason,omitempty"`
}
