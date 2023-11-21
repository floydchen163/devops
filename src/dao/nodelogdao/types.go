package nodelogdao

import "time"

type NodeLog struct {
	Id          uint   `json:"id"`
	NodeId      uint   `json:"nodeId"`
	Log         string `json:"logs"`
	GmtCreate   *time.Time
	GmtModified *time.Time
}
