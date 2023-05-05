package model

type UserVO struct {
	Id        uint   `json:"id"`
	UserName  string `json:"userName"`
	RealName  string `json:"realName"`
	RoleId    uint   `json:"roleId"`
	RoleName  string `json:"roleName"`
	GmtCreate string `json:"gmtCreate"`
}
