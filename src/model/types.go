package model

import (
	"database/sql"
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

func (user *User) GetNickName() string {
	userName := user.UserName
	realName := user.RealName
	if realName != "" {
		return realName
	}

	return userName
}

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

type UserServiceLine struct {
	Id            uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	UserId        uint       `gorm:"type:bigint(20) not null"`
	ServiceLineId uint       `gorm:"type:bigint(20) not null"`
	GmtCreate     *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified   *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}

type Role struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	RoleName    string     `gorm:"type:varchar(60) not null" json:"roleName"`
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

type DeployQuery struct {
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
	AppName  string `json:"appName"`
	Status   int    `json:"status"`
	FromDate string `json:"fromDate"`
	EndDate  string `json:"endDate"`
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

type DeployApply struct {
	Id               uint                `gorm:"primary_key;AUTO_INCREMENT"`
	AppName          string              `gorm:"type:varchar(60) not null"`
	FromImageVersion string              `gorm:"type:varchar(200) not null"`
	ImageVersion     string              `gorm:"type:varchar(200) not null"`
	FromReplicas     int64               `gorm:"type:int not null"`
	Replicas         int64               `gorm:"type:int not null"`
	ApplyId          uint                `gorm:"type:bigint(20) not null"`
	Description      string              `gorm:"type:text"`
	Status           common.DeployStatus `gorm:"type:tinyint(2)"`
	OperatorId       uint                `gorm:"type:bigint(20)"`
	PublishTime      *time.Time          `gorm:"type:datetime null"`
	RejectReason     sql.NullString      `gorm:"type:text"`
	GmtCreate        *time.Time          `gorm:"type:datetime not null"`
	GmtModified      *time.Time          `gorm:"type:datetime not null"`
	Resources        string              `gorm:"type:varchar(30) not null"`
}

func (d *DeployApply) GetApprovalMsg(approval string) string {
	fromImage := d.FromImageVersion
	idx := strings.Index(fromImage, "/")
	if idx != -1 {
		fromImage = fromImage[idx+1:]
	}

	toImage := d.ImageVersion
	idx = strings.Index(toImage, "/")
	if idx != -1 {
		toImage = toImage[idx+1:]
	}
	var st strings.Builder
	st.WriteString("## 发布审批信息")
	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(d.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 老版本：")
	st.WriteString(fromImage)
	st.WriteString("\r\n")
	st.WriteString("#### 新版本：")
	st.WriteString(toImage)
	st.WriteString("\r\n")
	st.WriteString("#### 审批人：")
	st.WriteString(approval)
	st.WriteString("\r\n")
	st.WriteString("#### 审批时间：")
	st.WriteString(d.GmtModified.Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	return st.String()
}

func (d *DeployApply) GetApplyMsg(name string) string {
	fromImage := d.FromImageVersion
	idx := strings.Index(fromImage, "/")
	if idx != -1 {
		fromImage = fromImage[idx+1:]
	}

	toImage := d.ImageVersion
	idx = strings.Index(toImage, "/")
	if idx != -1 {
		toImage = toImage[idx+1:]
	}
	var st strings.Builder
	st.WriteString("## 发布申请信息")
	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(d.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 老版本：")
	st.WriteString(fromImage)
	st.WriteString("\r\n")
	st.WriteString("#### 新版本：")
	st.WriteString(toImage)
	st.WriteString("\r\n")
	st.WriteString("#### 申请人：")
	st.WriteString(name)
	st.WriteString("\r\n")
	st.WriteString("#### 申请时间：")
	st.WriteString(d.GmtCreate.Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	return st.String()
}

func (d *DeployApply) GetImageName() string {
	version := d.ImageVersion
	images := strings.Split(version, ":")
	a := images[0]
	idx := strings.Index(a, "/")
	appImagePath := a[idx+1:]
	return appImagePath
}

func (d *DeployApply) IsApply() bool {
	return d.Status == common.Apply
}

func (d *DeployApply) IsApprove() bool {
	return d.Status == common.Approve
}
