package model

import (
	"devops/src/common"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

type User struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	UserName    string     `gorm:"type:varchar(60) not null" json:"userName" validate:"required,min=6,max=60"`
	Password    string     `gorm:"type:varchar(20) not null" json:"password" validate:"required,min=6,max=20"`
	RealName    string     `gorm:"type:varchar(60) not null" json:"realName" validate:"required,min=2,max=60"`
	GmtCreate   *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}

type AppImageInfo struct {
	Id          uint
	Name        string
	Tags        string
	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (a *AppImageInfo) GetShortName() string {
	name := a.Name
	if name == "" {
		return ""
	}
	names := strings.Split(name, "/")
	if len(names) > 1 {
		return names[1]
	}
	return names[0]
}

type UserQuery struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	UserName string `json:"userName"`
}

type Account struct {
	UserName string `validate:"required,min=6,max=20"`
	Password string `validate:"required,min=6,max=20"`
}

func (account *Account) GetEncryptAuthInfo() (string, error) {
	key := fmt.Sprintf("%s:%s", account.UserName, account.Password)
	bytes, err := common.AESEncrypt([]byte(key), []byte(common.AES_DEFAULT_SALT))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func GetDecryptAuthInfo(encryptInfo string) (Account, error) {
	stringBytes, err := base64.StdEncoding.DecodeString(encryptInfo)
	if err != nil {
		return Account{}, err
	}
	bytes, err := common.AESDecrypt(stringBytes, []byte(common.AES_DEFAULT_SALT))
	if err != nil {
		return Account{}, err
	}
	decryptInfo := string(bytes)
	userInfos := strings.Split(decryptInfo, ":")
	account := Account{
		UserName: userInfos[0],
		Password: userInfos[1],
	}
	return account, nil
}
