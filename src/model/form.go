package model

type PasswordChangeForm struct {
	Id          uint   `json:"id" validate:"required"`
	OldPassword string `json:"oldPassword" validate:"required,min=6,max=20"`
	Password    string `json:"password" validate:"required,min=6,max=20"`
}

type DeployForm struct {
	AppName      string `json:"appName"`
	ImageVersion string `json:"imageVersion"`
	Replicas     string `json:"replicas"`
}

type UserForm struct {
	Id       uint   `json:"id"`
	UserName string `json:"userName" validate:"required,min=6,max=60"`
	Password string `json:"password" validate:"required,min=6,max=20"`
	RealName string `json:"realName" validate:"required,min=2,max=60"`
	RoleId   uint   `json:"roleId" validate:"required"`
}
