package config

type ConfigForm struct {
	Id          uint64 `json:"id"`
	ConfigName  string `json:"configName" validate:"required"`
	ConfigDesc  string `json:"configDesc" validate:"required"`
	Content     string `json:"content" validate:"required"`
	IsParseVals bool   `json:"isParseVals"`
}

type ConfigAppVO struct {
	AppName     string `json:"appName"`
	GmtCreate   string `json:"gmtCreate"`
	GmtModified string `json:"gmtModified"`
}
