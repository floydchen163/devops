package app

import "devops/src/common"

type AppFileForm struct {
	AppId          uint64 `json:"appId"`
	ConfigId       uint64 `json:"configId"`
	MapperFilePath string `json:"mapperFilePath"`
}

type AppHostInfos struct {
	Hosts         []*HostInfo `json:"hosts,omitempty"`
	LastVisitTime int64
}

type HostInfo struct {
	Ip      string `json:"ip"`
	Port    int    `json:"port"`
	Healthy bool   `json:"healthy"`
	Weight  int    `json:"weight"`
}

func (h *HostInfo) ToString() string {
	return h.Ip + ":" + common.ToString(h.Port)
}
