package roleservice

import (
	"devops/src/model"
	"devops/src/service"
)

//根据userId获取角色信息
func GetRoleInfoByUserId(userId uint) (*model.Role, error) {
	db := service.GetPool()
	role := model.Role{}
	err := db.Raw("select r.id as id, r.role_name as role_name from user_role ur left join role r on ur.role_id = r.id where ur.user_id = ?", userId).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func ListRoles() ([]model.Role, error) {
	db := service.GetPool()
	var roles []model.Role
	err := db.Table("role").Find(&roles).Error
	if err != nil {
		return nil, err
	}

	return roles, nil
}

func GetRolesByIds(ids []uint) ([]model.Role, error) {
	db := service.GetPool()
	var roleList []model.Role
	err := db.Table("role").Where("id in ?", ids).Find(&roleList).Error
	if err != nil {
		return nil, err
	}
	return roleList, nil
}
