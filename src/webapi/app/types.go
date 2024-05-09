package app

type AppFileForm struct {
	AppId          uint64 `json:"appId"`
	ConfigId       uint64 `json:"configId"`
	MapperFilePath string `json:"mapperFilePath"`
}
