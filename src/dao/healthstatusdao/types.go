package healthstatusdao

import "time"

type HealthStatus struct {
	Id           uint
	AppName      string
	Instance     string
	HealthStatus bool
	GmtCreate    *time.Time
	GmtModified  *time.Time
}
