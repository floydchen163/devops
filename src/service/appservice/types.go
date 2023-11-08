package appservice

import (
	"devops/src/dao/appdao"
	"encoding/json"
	"fmt"
)

type AppTemplateVO struct {
	Id            uint                   `json:"id"`
	AppId         uint                   `json:"appId" validate:"required"`
	AppName       string                 `json:"appName" validate:"required"`
	ServiceName   string                 `json:"serverName"`
	Shell         string                 `json:"shell"`
	Image         string                 `json:"image" validate:"required"`
	Mounts        []appdao.MountInfo     `json:"mounts,omitempty"`
	HealthConfig  *appdao.HealthConfigVO `json:"healthConfig,omitempty"`
	HealthEnable  bool                   `json:"healthEnable"`
	Ports         []appdao.PortInfo      `json:"ports,omitempty"`
	NetworkMode   string                 `json:"networkMode" validate:"required"`
	StopWait      *int                   `json:"stopWait,omitempty" validate:"required"`
	HasSeq        bool                   `json:"HasSeq"`
	Envs          map[string]string      `json:"envs,omitempty"`
	RestartPolicy string                 `json:"restartPolicy" validate:"required"`
	GmtCreate     string                 `json:"gmtCreate,omitempty"`
	GmtModified   string                 `json:"gmtModified,omitempty"`
}

func (at *AppTemplateVO) GetEnvs() string {
	envs := at.Envs
	if envs == nil || len(envs) <= 0 {
		return ""
	}

	bytes, err := json.Marshal(envs)
	if err != nil {
		log.Error(fmt.Sprintf("marshal env text %s cause error:%v", envs, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetPorts() string {
	ports := at.Ports
	if ports == nil || len(ports) <= 0 {
		return ""
	}

	if at.NetworkMode == "host" {
		return ""
	}

	bytes, err := json.Marshal(ports)
	if err != nil {
		log.Error(fmt.Sprintf("marshal port text %s cause error:%v", ports, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetMount() string {
	mounts := at.Mounts
	if mounts == nil || len(mounts) <= 0 {
		return ""
	}

	bytes, err := json.Marshal(mounts)
	if err != nil {
		log.Error(fmt.Sprintf("marshal mount text %s cause error:%v", mounts, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetHealthConfig() string {
	if !at.HealthEnable {
		return ""
	}

	hc := at.HealthConfig
	if hc == nil || (*hc == appdao.HealthConfigVO{}) {
		return ""
	}

	bytes, err := json.Marshal(hc)
	if err != nil {
		log.Error(fmt.Sprintf("marshal healthConfig text %s cause error:%v", hc, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) IsHost() bool {
	return at.NetworkMode == "host"
}

type AppVO struct {
	Id              uint     `json:"id"`
	AppName         string   `json:"appName"`
	ServiceLineName string   `json:"serviceLineName"`
	ServiceLineId   uint     `json:"serviceLineId"`
	ServiceName     string   `json:"serviceName"`
	Ips             []string `json:"ips,omitempty"`
	GmtCreate       string   `json:"gmtCreate"`
	GmtModified     string   `json:"gmtModified"`
}
