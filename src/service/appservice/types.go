package appservice

import (
	"database/sql"
	"strings"
	"time"
)

type App struct {
	Id            uint           `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	AppName       string         `gorm:"type:varchar(100) not null" json:"appName"`
	ImagePath     string         `gorm:"type:varchar(200) null" json:"imagePath"`
	ServiceLineId uint           `gorm:"type:bigint(20)" json:"serviceLineId"`
	ServiceName   sql.NullString `gorm:"type:varchar(60)" json:"serviceName"`
	ImgVersion    sql.NullString `gorm:"type:varchar(100)" json:"imgVersion"`
	GmtCreate     *time.Time     `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified   *time.Time     `gorm:"type:datetime not null" json:"gmtModified"`
	AppStatus     uint           `gorm:"type:tinyint(2)" json:"appStatus"`
	Resources     string         `gorm:"type:varchar(30)" json:"resources"`
}

func (a *App) GetServiceName() string {
	sn := a.ServiceName
	if sn.Valid {
		return sn.String
	}
	return ""
}

func (a *App) GetShortImage() string {
	s := a.ImagePath
	idx := strings.Index(s, "/")
	return s[idx+1:]
}

func (a *App) GetFullImage() string {
	result := a.ImagePath
	v := a.ImgVersion
	if v.Valid {
		result = result + ":" + v.String
	}

	return result
}
