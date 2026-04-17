package model

type BnTradeReq struct {
	Symbol           string `json:"symbol"`
	Side             string `json:"side"`
	PositionSide     string `json:"positionSide"`
	Type             string `json:"type"`
	Quantity         string `json:"quantity"`
	NewClientOrderId string `json:"newClientOrderId"`
	NewOrderRespType string `json:"newOrderRespType"`
}

type BnTradeResp struct {
	OrderId       int64       `json:"orderId"`
	Symbol        string      `json:"symbol"`
	Status        string      `json:"status"`
	ClientOrderId string      `json:"clientOrderId"`
	Price         string      `json:"price"`
	AvgPrice      string      `json:"avgPrice"`
	OrigQty       string      `json:"origQty"`
	ExecutedQty   string      `json:"executedQty"`
	CumQty        string      `json:"cumQty"`
	CumQuote      string      `json:"cumQuote"`
	TimeInForce   string      `json:"timeInForce"`
	Type          string      `json:"type"`
	ReduceOnly    interface{} `json:"reduceOnly"`
	ClosePosition interface{} `json:"closePosition"`
	Side          string      `json:"side"`
	PositionSide  string      `json:"positionSide"`
	StopPrice     string      `json:"stopPrice"`
	WorkingType   string      `json:"workingType"`
	PriceProtect  interface{} `json:"priceProtect"`
	OrigType      string      `json:"origType"`
	UpdateTime    int64       `json:"updateTime"`
}

type CurPrice struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
	Time   int64  `json:"time"`
}

type BnAccountResp struct {
	TotalMarginBalance string        `json:"totalMarginBalance"`
	Positions          []*BnPosition `json:"positions"`
}

type BnPosition struct {
	Symbol           string `json:"symbol"`
	InitialMargin    string `json:"initialMargin"`
	MaintMargin      string `json:"maintMargin"`
	UnrealizedProfit string `json:"unrealizedProfit"`
	Leverage         string `json:"leverage"`
	Isolated         bool   `json:"isolated"`
	EntryPrice       string `json:"entryPrice"`
	PositionSide     string `json:"positionSide"`
	PositionAmt      string `json:"positionAmt"`
	UpdateTime       int64  `json:"updateTime"`
}

type BnKLinesReq struct {
	Symbol    string `json:"symbol"`
	Interval  string `json:"interval"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Limit     string `json:"limit"`
}

type BnKLine struct {
	OpenTime    int64
	Open        float64
	High        float64
	Low         float64
	Close       float64
	Volume      float64
	CloseTime   int64
	QuoteVolume float64
}

type BnFuturesResp struct {
	Symbols []FuturesSymbol `json:"symbols"`
}

type FuturesSymbol struct {
	Symbol       string `json:"symbol"`
	Pair         string `json:"pair"`
	ContractType string `json:"contractType"`
	OnboardDate  int64  `json:"onboardDate"`
	Status       string `json:"status"`
}

type AlphaTokenListResp struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Data    []AlphaToken `json:"data"`
}

type AlphaToken struct {
	Symbol      string `json:"symbol"`
	Name        string `json:"name"`
	AlphaId     string `json:"alphaId"`
	ListingCex  bool   `json:"listingCex"`
	Offline     bool   `json:"offline"`
	ListingTime int64  `json:"listingTime"`
	MarketCap   string `json:"marketCap"`
}

type AlphaSymbol struct {
	Symbol      string `json:"symbol"`
	OnboardDate int64  `json:"onboardDate"`
	MarketCap   string `json:"marketCap"`
}
