package userroleservice

import (
	"devops/src/model"
	"devops/src/service"
)

func SaveUserRole(userRole *model.UserRole) (bool, error) {
	db := service.GetPool()
	err := db.Table("user_role").Create(userRole).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func GetUserRoleByUserIds(userIds []uint) ([]model.UserRole, error) {
	db := service.GetPool()
	var userRoles []model.UserRole
	err := db.Table("user_role").Where("user_id in ?", userIds).Find(&userRoles).Error
	if err != nil {
		return nil, err
	}

	return userRoles, nil
}
