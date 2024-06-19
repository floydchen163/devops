package userservice

import (
	"devops/src/common"
	"encoding/base64"
	"fmt"
	"strings"
)

type UserVO struct {
	Id         uint   `json:"id"`
	UserName   string `json:"userName"`
	RealName   string `json:"realName"`
	RoleId     uint   `json:"roleId"`
	RoleName   string `json:"roleName"`
	GmtCreate  string `json:"gmtCreate"`
	ServiceIds []uint `json:"serviceLineIds"`
	Status     int    `json:"status"`
}

type UserQuery struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	UserName string `json:"userName"`
}

type Account struct {
	UserName string `validate:"required,min=3,max=20"`
	Password string `validate:"required,min=6,max=20"`
}

func (account *Account) GetEncryptAuthInfo() (string, error) {
	key := fmt.Sprintf("%s:%s", account.UserName, account.Password)
	bytes, err := common.AESEncrypt([]byte(key), []byte(common.AesDefaultSalt))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

func (account Account) GetBaseEncryptAuthInfo() (string, error) {
	authorization := common.AuthorizationHeader(account.UserName, account.Password)
	return authorization, nil
}

func DecodeAuthorization(auth string) (*Account, error) {
	idx := strings.Index(auth, "Basic ")
	var t = auth
	if idx != -1 {
		t = auth[idx+6:]
	}

	bytes, err := base64.StdEncoding.DecodeString(common.BytesToString([]byte(t)))
	if err != nil {
		return nil, err
	}

	result := Account{}

	authInfo := string(bytes)
	splitSignIdx := strings.Index(authInfo, ":")
	if splitSignIdx == -1 {
		return nil, common.OpsError("验证信息不符合规范")
	}
	result.UserName = authInfo[:splitSignIdx]
	result.Password = authInfo[splitSignIdx+1:]
	return &result, nil

}

func GetDecryptAuthInfo(encryptInfo string) (Account, error) {
	stringBytes, err := base64.StdEncoding.DecodeString(encryptInfo)
	if err != nil {
		return Account{}, err
	}
	bytes, err := common.AESDecrypt(stringBytes, []byte(common.AesDefaultSalt))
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
