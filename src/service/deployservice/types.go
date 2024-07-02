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

type BatchItem interface {
	GetSeq() int
	SetSeq(seq *int) bool
	GetNodeId() uint64
}

type RestartItem struct {
	NodeId uint64
	Seq    *int
}

func (r *RestartItem) GetSeq() int {
	return *r.Seq
}

func (r *RestartItem) SetSeq(s *int) bool {
	r.Seq = s
	return true
}

func (r *RestartItem) GetNodeId() uint64 {
	return r.NodeId
}

type BatchApplyDeployNodeItem struct {
	Id          uint64
	ApplyId     uint64
	NodeId      uint64
	NodeIp      string
	Status      int
	Seq         *int
	Logs        string
	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (b *BatchApplyDeployNodeItem) GetSeq() int {
	return *b.Seq
}

func (b *BatchApplyDeployNodeItem) SetSeq(s *int) bool {
	b.Seq = s
	return true
}

func (b *BatchApplyDeployNodeItem) GetNodeId() uint64 {
	return b.NodeId
}

type BatchList struct {
	ItemList []BatchItem
}

func (d *BatchList) GetBatchNodes() map[int]*[]BatchItem {
	batchNum := d.getBatchNum()
	deployNodes := d.ItemList
	size := len(deployNodes)
	if size <= 0 {
		return nil
	}
	pageSize := size / batchNum
	if size%batchNum != 0 {
		pageSize++
	}
	var batchNodes = make(map[int]*[]BatchItem, 0)

	for i, e := range deployNodes {
		var num = i / pageSize
		list, exists := batchNodes[num]
		if !exists {
			list = &[]BatchItem{}
			batchNodes[num] = list
		}

		*list = append(*list, e)
	}

	return batchNodes
}

func (d *BatchList) getBatchNum() int {
	size := len(d.ItemList)
	if size <= 1 {
		return 1
	}

	if size < 5 {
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
