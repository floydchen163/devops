package model

import (
	"devops/src/common"
	"time"
)

type UserVO struct {
	Id        uint   `json:"id"`
	UserName  string `json:"userName"`
	RealName  string `json:"realName"`
	RoleId    uint   `json:"roleId"`
	RoleName  string `json:"roleName"`
	GmtCreate string `json:"gmtCreate"`
}

type DeployVO struct {
	Id                  uint                `json:"id"`
	AppName             string              `json:"appName"`
	ImageVersion        string              `json:"imageVersion"`
	CurrentImageVersion string              `json:"currentImageVersion"`
	Replicas            int64               `json:"replicas"`
	CurrentReplicas     int64               `json:"currentReplicas"`
	ApplyId             uint                `json:"applyId"`
	Description         string              `json:"description"`
	Status              common.DeployStatus `json:"status"`
	StatusShow          string              `json:"statusShow"`
	OperationId         uint                `json:"operationId"`
	PublishTime         *time.Time          `json:"publishTime"`
	GmtCreate           *time.Time          `json:"gmtCreate"`
	GmtModified         *time.Time          `json:"gmtModified"`
	LastModified        string              `json:"lastModified"`
	ApplyName           string              `json:"applyName"`
}
