package model

type OpenPairReq struct {
	Long  string `json:"long"`
	Short string `json:"short"`
}

type NewCryptoListReq struct {
	FilterNoBN      bool `json:"filter_no_bn"`       // 过滤没有上bn期货的项目
	FilterNoBNAlpha bool `json:"filter_no_bn_alpha"` // 过滤没有上bn alpha的项目
}
