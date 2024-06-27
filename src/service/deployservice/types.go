package deployservice

import (
	"devops/src/common"
	"devops/src/dao/applydeploynodedao"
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

type DeployApplyBatch struct {
	ApplyDeployNodes []applydeploynodedao.ApplyDeployNode
}

func (d *DeployApplyBatch) GetBatchNodes() map[int]*[]applydeploynodedao.ApplyDeployNode {
	batchNum := d.getBatchNum()
	deployNodes := d.ApplyDeployNodes
	size := len(deployNodes)
	if size <= 0 {
		return nil
	}
	pageSize := size / batchNum
	if size%batchNum != 0 {
		pageSize++
	}
	var batchNodes = make(map[int]*[]applydeploynodedao.ApplyDeployNode, 0)

	for i, e := range deployNodes {
		var num = i / pageSize
		list, exists := batchNodes[num]
		if !exists {
			list = &[]applydeploynodedao.ApplyDeployNode{}
			batchNodes[num] = list
		}

		*list = append(*list, e)
	}

	return batchNodes
}

func (d *DeployApplyBatch) getBatchNum() int {
	size := len(d.ApplyDeployNodes)
	if size <= 1 {
		return 1
	}

	if size < 8 {
		return 2
	}

	if size < 20 {
		return 3
	}

	if size < 100 {
		return 4
	}
	return 5
}

type ApplyDeployNodeVO struct {
	Id          uint64                               `json:"id"`
	ApplyId     uint64                               `json:"applyId"`
	NodeId      uint64                               `json:"nodeId"`
	Status      applydeploynodedao.ApplyDeployStatus `json:"status"`
	NodeIp      string                               `json:"nodeIp"`
	GmtModified string                               `json:"gmtModified"`
}
