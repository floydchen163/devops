package appdao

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

type AppTemplate struct {
	Id              uint
	AppId           uint
	AppName         string
	Shell           string
	Image           string
	Envs            string
	Ports           string
	Mounts          string
	NetworkMode     string
	Health          string
	HealthCheckUrl  string
	HealthCheckType int
	HealthCheckPath string
	CloseWait       int
	HasSeq          bool
	RestartPolicy   string
	Cpus            float32
	Memory          int
	GmtCreate       *time.Time
	GmtModified     *time.Time
	Privileged      bool
	User            string
	CmdEnabled      bool
	CmdText         string
	CmdArgs         string
}

type AppCheckInfo struct {
	AppId           uint
	AppName         string
	HealthCheckUrl  string
	HealthCheckType int
	HealthCheckPath string
}

func (info *AppCheckInfo) GetNodeHealthPath(ip string) string {
	s := fmt.Sprintf("http://%s:%s%s", ip, info.HealthCheckUrl, info.HealthCheckPath)
	return s
}

type MountInfo struct {
	Source      string `json:"source,omitempty"`
	Destination string `json:"destination,omitempty"`
}

type PortInfo struct {
	PublicPort  string `json:"publicPort"`
	PrivatePort string `json:"privatePort"`
}

type HealthConfigVO struct {
	Test        string `json:"test,omitempty"`
	Interval    int    `json:"interval,omitempty"`
	Timeout     int    `json:"timeout,omitempty"`
	StartPeriod int    `json:"startPeriod,omitempty"`
	Retries     int    `json:"retries,omitempty"`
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
