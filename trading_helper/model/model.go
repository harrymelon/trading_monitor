package model

import "github.com/shopspring/decimal"

type Strategy struct {
	List []Pairs `json:"list"`
}

type Pairs struct {
	Long   string  `json:"long"`
	Short  string  `json:"short"`
	Stop   float64 `json:"stop"`
	Top    float64 `json:"top"`
	Bottom float64 `json:"bottom"`
	Cur    float64 `json:"cur"`
}

type PositionPairs struct {
	Long   PositionPair `json:"long"`
	Short  PositionPair `json:"short"`
	Ratio  float64      `json:"ratio"`
	Profit float64      `json:"profit"`
	Entry  float64      `json:"entry"`
}

type PositionPair struct {
	Key        string          `json:"key"`
	EntryPrice decimal.Decimal `json:"entry_price"`
	CurPrice   decimal.Decimal `json:"cur_price"`
	Amount     decimal.Decimal `json:"amount"`
	Side       string          `json:"side"`
}
