package appservice

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type App struct {
	Id            uint           `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	AppName       string         `gorm:"type:varchar(100) not null" json:"appName"`
	ImagePath     string         `gorm:"type:varchar(200) null" json:"imagePath"`
	ServiceLineId uint           `gorm:"type:bigint(20)" json:"serviceLineId"`
	ServiceName   sql.NullString `gorm:"type:varchar(60)" json:"serviceName"`
	ImgVersion    sql.NullString `gorm:"type:varchar(100)" json:"imgVersion"`
	GmtCreate     *time.Time     `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified   *time.Time     `gorm:"type:datetime not null" json:"gmtModified"`
	AppStatus     uint           `gorm:"type:tinyint(2)" json:"appStatus"`
	Resources     string         `gorm:"type:varchar(30)" json:"resources"`
}

func (a *App) GetServiceName() string {
	sn := a.ServiceName
	if sn.Valid {
		return sn.String
	}
	return ""
}

func (a *App) GetShortImage() string {
	s := a.ImagePath
	idx := strings.Index(s, "/")
	return s[idx+1:]
}

func (a *App) GetFullImage() string {
	result := a.ImagePath
	v := a.ImgVersion
	if v.Valid {
		result = result + ":" + v.String
	}

	return result
}

type MountInfo struct {
	Source      string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
}

type PortInfo struct {
	PublicPort  string `json:"publicPort"`
	PrivatePort string `json:"privatePort"`
}

type AppTemplate struct {
	Id            uint
	AppId         uint
	AppName       string
	Shell         string
	Image         string
	Envs          string
	Ports         string
	Mounts        string
	NetworkMode   string
	Health        string
	CloseWait     int
	HasSeq        bool
	RestartPolicy string
	GmtCreate     *time.Time
	GmtModified   *time.Time
}

func (at *AppTemplate) GetHealthConfig() (*HealthConfigVO, error) {
	health := at.Health
	if health == "" || health == "{}" {
		return nil, nil
	}
	var hc HealthConfigVO
	err := json.Unmarshal([]byte(health), &hc)
	if err != nil {
		return nil, err
	}

	return &hc, nil
}

func (at *AppTemplate) GetMounts() ([]MountInfo, error) {
	mounts := at.Mounts
	if mounts == "" || mounts == "[]" {
		return nil, nil
	}

	var mountList []MountInfo
	err := json.Unmarshal([]byte(mounts), &mountList)
	if err != nil {
		return nil, err
	}

	return mountList, nil
}

func (at *AppTemplate) GetPorts() ([]PortInfo, error) {
	ports := at.Ports
	if ports == "" || ports == "[]" {
		return nil, nil
	}

	var portList []PortInfo
	err := json.Unmarshal([]byte(ports), &portList)
	if err != nil {
		return nil, err
	}

	return portList, nil
}

func (at *AppTemplate) GetEnvs() (map[string]string, error) {
	envs := at.Envs
	if envs == "" || envs == "{}" {
		return nil, nil
	}

	var envMap map[string]string
	err := json.Unmarshal([]byte(envs), &envMap)
	if err != nil {
		return nil, err
	}

	return envMap, nil
}

type HealthConfigVO struct {
	Test        string `json:"test,omitempty"`
	Interval    int    `json:"interval,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	StartPeriod int    `json:"startPeriod,omitempty"`
	Retries     int    `json:"retries,omitempty"`
}

type AppTemplateVO struct {
	Id            uint              `json:"id"`
	AppId         uint              `json:"appId" validate:"required"`
	AppName       string            `json:"appName" validate:"required"`
	Shell         string            `json:"shell"`
	Image         string            `json:"image" validate:"required"`
	Mounts        []MountInfo       `json:"mounts,omitempty"`
	HealthConfig  *HealthConfigVO   `json:"healthConfig,omitempty"`
	HealthEnable  bool              `json:"healthEnable"`
	Ports         []PortInfo        `json:"ports,omitempty"`
	NetworkMode   string            `json:"networkMode" validate:"required"`
	StopWait      *int              `json:"stopWait,omitempty" validate:"required"`
	HasSeq        bool              `json:"HasSeq"`
	Envs          map[string]string `json:"envs,omitempty"`
	RestartPolicy string            `json:"restartPolicy" validate:"required"`
	GmtCreate     string            `json:"gmtCreate,omitempty"`
	GmtModified   string            `json:"gmtModified,omitempty"`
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
	if hc == nil || (*hc == HealthConfigVO{}) {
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
