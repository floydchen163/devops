package userdao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
)

const UserTab = "user"

// 根据id获取用户信息
func GetUserInfoById(id uint) (*User, error) {
	db := commondao.GetPool()
	user := User{}
	if err := db.Table(UserTab).Where("id=?", id).Find(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

//根据username获取用户信息
func GetUserInfoByName(name string) (*User, error) {
	db := commondao.GetPool()
	user := User{}
	err := db.Table(UserTab).Where("user_name=?", name).First(&user).Error
	if err != nil {
		return nil, err
	}

	if user == (User{}) {
		return nil, common.OpsError("当前用户不存在！")
	}
	return &user, nil
}

// 添加用户
func AddUser(user *User) (uint, error) {
	db := commondao.GetPool()
	err := db.Table(UserTab).Create(&user).Error
	if err != nil {
		return 0, err
	}

	return user.Id, nil
}

func GetUserList(ids []uint) ([]User, error) {
	var result []User
	if ids == nil || len(ids) <= 0 {
		return result, nil
	}
	db := commondao.GetPool()
	//var users []model.User
	err := db.Table(UserTab).Where("id in ?", ids).Find(&result).Error
	if err != nil {
		return nil, err
	}

	return result, nil
}

// 修改用户信息
func ModifyUser(user *User) (bool, error) {
	db := commondao.GetPool()
	err := db.Table(UserTab).Where("id=?", user.Id).UpdateColumns(user).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// 删除用户
func DeleteUser(id uint64) (bool, error) {
	db := commondao.GetPool()
	db.Exec("delete from user_role where user_id = ?", id)
	db.Exec("delete from user where id=?", id)
	return true, nil
}

// 根据id判断用户是否存在
func ExistsUser(id uint64) (bool, error) {
	var count int64
	db := commondao.GetPool()
	err := db.Table(UserTab).Where("id=?", id).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// 根据username判断用户是否存在
func ExistsUserByName(name string) (bool, error) {
	var count int64
	db := commondao.GetPool()
	err := db.Table(UserTab).Where("user_name=?", name).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
