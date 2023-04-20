package model

type PasswordChangeForm struct {
	Id          uint   `json:"id" validate:"required"`
	OldPassword string `json:"oldPassword" validate:"required,min=6,max=20"`
	Password    string `json:"password" validate:"required,min=6,max=20"`
}
