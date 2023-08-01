package model

type PasswordChangeForm struct {
	UserName string `json:"userName" validate:"required"`
	Password string `json:"password" validate:"required,min=6,max=20"`
}

type DeployForm struct {
	AppName      string `json:"appName" validate:"required"`
	ImageVersion string `json:"imageVersion" validate:"required"`
	Replicas     string `json:"replicas" validate:"required"`
	Description  string `json:"description" validate:"required,min=4,max=500"`
}

type ScaleAppForm struct {
	AppName      string `json:"appName" validate:"required"`
	Replicas     string `json:"replicas" validate:"required"`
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
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
}

type ForbiddenRuleForm struct {
	RuleName string `json:"ruleName" validate:"required,min=3,max=60"`
	FromDate string `json:"fromDate" validate:"required"`
	EndDate  string `json:"endDate" validate:"required"`
}
