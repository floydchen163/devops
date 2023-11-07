package userroledao

import (
	"devops/src/dao/commondao"
)

const UserRoleTab = "user_role"

func SaveUserRole(userRole *UserRole) (bool, error) {
	db := commondao.GetPool()
	err := db.Table(UserRoleTab).Create(userRole).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func ModifyUserRole(userRole *UserRole) (bool, error) {
	db := commondao.GetPool()
	id := userRole.UserId
	err := db.Table(UserRoleTab).Where("user_id = ?", id).Updates(&userRole).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetUserRoleByUserIds(userIds []uint) ([]UserRole, error) {
	db := commondao.GetPool()
	var userRoles []UserRole
	err := db.Table(UserRoleTab).Where("user_id in ?", userIds).Find(&userRoles).Error
	if err != nil {
		return nil, err
	}

	return userRoles, nil
}
