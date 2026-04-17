package model

type BybitAnnouncementResp struct {
	RetCode int    `json:"retCode"`
	RetMsg  string `json:"retMsg"`
	Result  struct {
		Total int                 `json:"total"`
		List  []BybitAnnouncement `json:"list"`
	} `json:"result"`
}

type BybitAnnouncement struct {
	Title       string   `json:"title"`
	Tags        []string `json:"tags"`
	PublishTime int64    `json:"publishTime"`
}
