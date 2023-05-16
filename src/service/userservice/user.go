package userservice

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
)

// 根据id获取用户信息
func GetUserInfoById(id uint) (*model.User, error) {
	db := service.GetPool()
	user := model.User{}
	if err := db.Table("user").Where("id=?", id).Find(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

//根据username获取用户信息
func GetUserInfoByName(name string) (*model.User, error) {
	db := service.GetPool()
	user := model.User{}
	err := db.Table("user").Where("user_name=?", name).First(&user).Error
	if err != nil {
		return nil, err
	}

	if user == (model.User{}) {
		return nil, common.OpsError("当前用户不存在！")
	}
	return &user, nil
}

// 添加用户
func AddUser(user *model.User) (uint, error) {
	db := service.GetPool()
	err := db.Table("user").Create(&user).Error
	if err != nil {
		return 0, err
	}

	return user.Id, nil
}

func GetUserList(ids []uint) ([]model.User, error) {
	var result []model.User
	if ids == nil || len(ids) <= 0 {
		return result, nil
	}
	db := service.GetPool()
	//var users []model.User
	err := db.Table("user").Where("id in ?", ids).Find(&result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}

// 修改用户信息
func ModifyUser(user *model.User) (bool, error) {
	db := service.GetPool()
	err := db.Table("user").Where("id=?", user.Id).UpdateColumns(user).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// 删除用户
func DeleteUser(id uint64) (bool, error) {
	db := service.GetPool()
	db.Exec("delete from user_role where user_id = ?", id)
	db.Exec("delete from user where id=?", id)
	return true, nil
}

// 根据id判断用户是否存在
func ExistsUser(id uint64) (bool, error) {
	var count int64
	db := service.GetPool()
	err := db.Table("user").Where("id=?", id).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// 根据username判断用户是否存在
func ExistsUserByName(name string) (bool, error) {
	var count int64
	db := service.GetPool()
	err := db.Table("user").Where("user_name=?", name).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
