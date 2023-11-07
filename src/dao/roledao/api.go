package roledao

import (
	"devops/src/dao/commondao"
)

func GetRoleInfoByUserId(userId uint) (*Role, error) {
	db := commondao.GetPool()
	role := Role{}
	err := db.Raw("select r.id as id, r.role_name as role_name from user_role ur left join role r on ur.role_id = r.id where ur.user_id = ?", userId).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func ListRoles() ([]Role, error) {
	db := commondao.GetPool()
	var roles []Role
	err := db.Table("role").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	return roles, nil
}

func GetRolesByIds(ids []uint) ([]Role, error) {
	db := commondao.GetPool()
	var roleList []Role
	err := db.Table("role").Where("id in ?", ids).Find(&roleList).Error
	if err != nil {
		return nil, err
	}
	return roleList, nil
}
