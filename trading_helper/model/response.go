package model

type GetCurPositionsResp struct {
	List []*CurPair `json:"list"`
}

type CurPair struct {
	LongKey     string `json:"long_key"`
	LongProfit  string `json:"long_profit"`
	ShortKey    string `json:"short_key"`
	ShortProfit string `json:"short_profit"`
	Input       string `json:"input"`
	Profit      string `json:"profit"`
	Ratio       string `json:"ratio"`
	Top         string `json:"top"`
	Bottom      string `json:"bottom"`
}

type NewCryptoListResp struct {
	Info  []StartInfo `json:"info"`
	Count int         `json:"count"`
}
type StartInfo struct {
	Symbol       string `json:"symbol"`
	StartBN      string `json:"start_bn"`
	StartBNAlpha string `json:"start_bn_alpha"`
}
