package appservice

import "time"

type App struct {
	Id            uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	AppName       string     `gorm:"type:varchar(100) not null" json:"appName"`
	ServiceLineId uint       `gorm:"type:bigint(20)" json:"serviceLineId"`
	ServiceName   string     `gorm:"type:varchar(60)" json:"serviceName"`
	GmtCreate     *time.Time `gorm:"type:datetime not null"`
	GmtModified   *time.Time `gorm:"type:datetime not null"`
}
