package model

type NewListingAnalysisReq struct {
	StartDate string `json:"start_date"` // 合约上线开始日期，默认3个月前
	EndDate   string `json:"end_date"`   // 可选，默认今天
}

type NewListingSymbolResult struct {
	Symbol      string  `json:"symbol"`
	ListingDate string  `json:"listing_date"` // 币安合约实际上线日期
	Change1H    float64 `json:"change_1h"`    // 上线后1小时涨跌幅 %
	Change1D    float64 `json:"change_1d"`    // 上线后1天涨跌幅 %
	Change1M    float64 `json:"change_1m"`    // 上线后1个月涨跌幅 %
	Change3M    float64 `json:"change_3m"`    // 上线后3个月涨跌幅 %
}

type MonthCluster struct {
	Month       string  `json:"month"`
	Count       int     `json:"count"`
	AvgChange1H float64 `json:"avg_change_1h"`
	AvgChange1D float64 `json:"avg_change_1d"`
	AvgChange1M float64 `json:"avg_change_1m"`
	AvgChange3M float64 `json:"avg_change_3m"`
	Trend1M     string  `json:"trend_1m"`    // 1月趋势判断
	Trend3M     string  `json:"trend_3m"`    // 3月趋势判断
	DownRate1M  float64 `json:"down_rate_1m"` // 1月下跌占比 %
	DownRate3M  float64 `json:"down_rate_3m"` // 3月下跌占比 %
}

type NewListingAnalysisResult struct {
	StartDate   string                  `json:"start_date"`
	EndDate     string                  `json:"end_date"`
	Total       int                     `json:"total"`
	Symbols     []NewListingSymbolResult `json:"symbols"`
	Clusters    []MonthCluster          `json:"clusters"`
	GeneratedAt int64                   `json:"generated_at"`
}

type AnalysisStatus struct {
	Status   string `json:"status"`    // generating, ready, not_found
	CacheKey string `json:"cache_key"`
}
