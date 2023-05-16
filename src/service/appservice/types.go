package appservice

import "time"

type App struct {
	Id            uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	AppName       string     `gorm:"type:varchar(100) not null" json:"appName"`
	ImagePath     string     `gorm:"type:varchar(200) null" json:"imagePath"`
	ServiceLineId uint       `gorm:"type:bigint(20)" json:"serviceLineId"`
	ServiceName   string     `gorm:"type:varchar(60)" json:"serviceName"`
	GmtCreate     *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified   *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}
