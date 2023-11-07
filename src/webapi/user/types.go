package user

type PasswordChangeForm struct {
	UserName string `json:"userName" validate:"required"`
	Password string `json:"password" validate:"required,min=6,max=20"`
}

type UserForm struct {
	Id         uint   `json:"id"`
	UserName   string `json:"userName" validate:"required,min=6,max=60"`
	Password   string `json:"password" validate:"required,min=6,max=20"`
	RealName   string `json:"realName" validate:"required,min=2,max=60"`
	RoleId     uint   `json:"roleId" validate:"required"`
	ServiceIds []uint `json:"serviceLineIds" validate:"required"`
}
