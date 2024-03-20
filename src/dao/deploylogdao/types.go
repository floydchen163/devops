package deploylogdao

import "time"

type DeployLog struct {
	Id          uint
	AppName     string
	Instance    string
	GmtCreate   *time.Time
	GmtModified *time.Time
}
