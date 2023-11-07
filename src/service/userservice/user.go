package userservice

import (
	"devops/src/dao/userdao"
)

// 根据id获取用户信息
func GetUserInfoById(id uint) (*userdao.User, error) {
	return userdao.GetUserInfoById(id)
}

//根据username获取用户信息
func GetUserInfoByName(name string) (*userdao.User, error) {
	return userdao.GetUserInfoByName(name)
}

// 添加用户
func AddUser(user *userdao.User) (uint, error) {
	return userdao.AddUser(user)
}

func GetUserList(ids []uint) ([]userdao.User, error) {
	return userdao.GetUserList(ids)
}

// 修改用户信息
func ModifyUser(user *userdao.User) (bool, error) {
	return userdao.ModifyUser(user)
}

// 删除用户
func DeleteUser(id uint64) (bool, error) {
	return userdao.DeleteUser(id)
}

// 根据id判断用户是否存在
func ExistsUser(id uint64) (bool, error) {
	return userdao.ExistsUser(id)
}

// 根据username判断用户是否存在
func ExistsUserByName(name string) (bool, error) {
	return userdao.ExistsUserByName(name)
}
