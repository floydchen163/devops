package serviceline

type LineAppVO struct {
	AppName     string `json:"appName"`
	GmtCreate   string `json:"gmtCreate"`
	GmtModified string `json:"gmtModified"`
}

type LineUserVO struct {
	UserName  string `json:"userName"`
	RealName  string `json:"realName"`
	Status    int    `json:"status"`
	GmtCreate string `json:"gmtCreate"`
}
