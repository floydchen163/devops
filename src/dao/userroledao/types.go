package userroledao

import "time"

type UserRole struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	UserId      uint       `gorm:"type:bigint(20) not null"`
	RoleId      uint       `gorm:"type:bigint(20) not null"`
	GmtCreate   *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}

type UserRoleExt struct {
	UserId   uint
	RoleId   uint
	RoleName string
}
