package configdao

import "time"

type Config struct {
	Id          uint64     `gorm:"primary_key"`
	ConfigName  string     `gorm:"type:varchar(128);not null;unique_index"`
	ConfigDesc  string     `gorm:"type:varchar(256);not null"`
	Content     string     `gorm:"type:text;not null" json:"content"`
	IsParseVals bool       `gorm:"type:TINYINT(1) not null" json:"isParseVals"`
	GmtCreate   *time.Time `gorm:"not null"`
	GmtModified *time.Time `gorm:"not null"`
}
