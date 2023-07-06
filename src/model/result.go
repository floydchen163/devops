package model

import (
	"devops/src/common"
	"time"
)

type UserVO struct {
	Id         uint   `json:"id"`
	UserName   string `json:"userName"`
	RealName   string `json:"realName"`
	RoleId     uint   `json:"roleId"`
	RoleName   string `json:"roleName"`
	GmtCreate  string `json:"gmtCreate"`
	ServiceIds []uint `json:"serviceLineIds"`
}

type DeployVO struct {
	Id                  uint                `json:"id"`
	AppName             string              `json:"appName"`
	Resources           string              `json:"resources"`
	ImageVersion        string              `json:"imageVersion"`
	CurrentImageVersion string              `json:"currentImageVersion"`
	Replicas            int64               `json:"replicas"`
	CurrentReplicas     int64               `json:"currentReplicas"`
	ApplyId             uint                `json:"applyId"`
	Description         string              `json:"description"`
	Status              common.DeployStatus `json:"status"`
	StatusShow          string              `json:"statusShow"`
	OperatorId          uint                `json:"operatorId"`
	PublishTime         *time.Time          `json:"publishTime"`
	RejectReason        string              `json:"rejectReason"`
	GmtCreate           *time.Time          `json:"gmtCreate"`
	GmtModified         *time.Time          `json:"gmtModified"`
	LastModified        string              `json:"lastModified"`
	ApplyName           string              `json:"applyName"`
	ApprovalName        string              `json:"approvalName"`
}

type ServiceLineVO struct {
	Id              uint   `json:"id"`
	ServiceLineName string `json:"serviceLineName"`
	GmtCreate       string `json:"gmtCreate"`
	GmtModified     string `json:"gmtModified"`
}

type AppVO struct {
	Id              uint   `json:"id"`
	AppName         string `json:"appName"`
	ServiceLineName string `json:"serviceLineName"`
	ServiceLineId   uint   `json:"serviceLineId"`
	ServiceName     string `json:"serviceName"`
	GmtCreate       string `json:"gmtCreate"`
	GmtModified     string `json:"gmtModified"`
}

type DeployForbiddenVO struct {
	Id          uint   `json:"id"`
	RuleName    string `json:"ruleName"`
	FromDate    string `json:"fromDate"`
	EndDate     string `json:"endDate"`
	GmtCreate   string `json:"gmtCreate"`
	GmtModified string `json:"gmtModified"`
}