package deployservice

import (
	"devops/src/common"
	"time"
)

type DeployQuery struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	AppName  string `json:"appName"`
	Status   int    `json:"status"`
	FromDate string `json:"fromDate"`
	EndDate  string `json:"endDate"`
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
