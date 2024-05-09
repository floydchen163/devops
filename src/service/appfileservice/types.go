package appfileservice

type AppFileConfig struct {
	Id             uint64 `json:"id"`
	ConfigId       uint64 `json:"configId"`
	ConfigName     string `json:"configName"`
	ConfigDesc     string `json:"configDesc"`
	MapperFilePath string `json:"mapperFilePath"`
}
