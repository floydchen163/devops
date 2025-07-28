package applydeploynodedao

import "time"

type ApplyDeployNode struct {
	Id          uint64            `gorm:"primary_key;AUTO_INCREMENT"`
	ApplyId     uint64            `gorm:"type:bigint(20) not null"`
	AppName     string            `gorm:"type:varchar(60) null"`
	NodeId      uint64            `gorm:"type:bigint(20) not null"`
	NodeIp      string            `gorm:"type:varchar(60)"`
	Status      ApplyDeployStatus `gorm:"type:tinyint(2) not null"`
	Seq         *int              `gorm:"-"`
	Logs        string
	GmtCreate   *time.Time
	GmtModified *time.Time
}

type ApplyDeployStatus int

const (
	ApplyDeployStatusNotRun  ApplyDeployStatus = 1
	ApplyDeployStatusRunning ApplyDeployStatus = 2
	ApplyDeployStatusSuccess ApplyDeployStatus = 3
	ApplyDeployStatusFail    ApplyDeployStatus = 4
)
