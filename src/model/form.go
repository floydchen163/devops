package model

type PasswordChangeForm struct {
	Id          uint   `json:"id" validate:"required"`
	OldPassword string `json:"oldPassword" validate:"required,min=6,max=20"`
	Password    string `json:"password" validate:"required,min=6,max=20"`
}

type DeployForm struct {
	AppName      string `json:"appName" validate:"required"`
	ImageVersion string `json:"imageVersion" validate:"required"`
	Replicas     string `json:"replicas" validate:"required"`
	Description  string `json:"description" validate:"required"`
}

type UserForm struct {
	Id         uint   `json:"id"`
	UserName   string `json:"userName" validate:"required,min=6,max=60"`
	Password   string `json:"password" validate:"required,min=6,max=20"`
	RealName   string `json:"realName" validate:"required,min=2,max=60"`
	RoleId     uint   `json:"roleId" validate:"required"`
	ServiceIds []uint `json:"serviceLineIds" validate:"required"`
}

type SearchForm struct {
	Name     string `json:"name"`
	PageNum   int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
}
