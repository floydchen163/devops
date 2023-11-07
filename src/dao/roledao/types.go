package roledao

import "time"

type Role struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	RoleName    string     `gorm:"type:varchar(60) not null" json:"roleName"`
	GmtCreate   *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}
