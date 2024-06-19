package userdao

import "time"

const (
	UserStatusNormal = 1
	UserStatusLocked = 2
)

type User struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	UserName    string     `gorm:"type:varchar(60) not null" json:"userName" validate:"required,min=6,max=60"`
	Password    string     `gorm:"type:varchar(20) not null" json:"password" validate:"required,min=6,max=20"`
	RealName    string     `gorm:"type:varchar(60) not null" json:"realName" validate:"required,min=2,max=60"`
	GmtCreate   *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
	Status      int        `gorm:"type:tinyint(1) not null" json:"status"`
}

func (user *User) GetNickName() string {
	userName := user.UserName
	realName := user.RealName
	if realName != "" {
		return realName
	}

	return userName
}

func (user *User) IsValid() bool {
	return user.Status == UserStatusNormal
}
