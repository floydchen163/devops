package configservice

type ConfigVO struct {
	Id          uint64 `json:"id"`
	ConfigName  string `json:"configName" validate:"required"`
	ConfigDesc  string `json:"configDesc" validate:"required"`
	Content     string `json:"content" validate:"required"`
	IsParseVals bool   `json:"isParseVals"`
	GmtModified string `json:"gmtModified"`
}
