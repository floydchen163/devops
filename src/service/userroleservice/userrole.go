package userroleservice

import (
	"devops/src/dao/userroledao"
)

func SaveUserRole(userRole *userroledao.UserRole) (bool, error) {
	return userroledao.SaveUserRole(userRole)
}

func GetUserRoleByUserIds(userIds []uint) ([]userroledao.UserRole, error) {
	return userroledao.GetUserRoleByUserIds(userIds)
}
