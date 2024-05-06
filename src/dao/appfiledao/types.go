package appfiledao

import "time"

type AppFile struct {
	Id             uint64     `gorm:"primary_key"`
	AppId          uint64     `gorm:"type:bigint(20);not null"`
	ConfigId       uint64     `gorm:"type:bigint(20);not null"`
	MapperFilePath string     `gorm:"type:varchar(512);not null"`
	GmtCreate      *time.Time `gorm:"not null"`
	GmtModified    *time.Time `gorm:"not null"`
}
