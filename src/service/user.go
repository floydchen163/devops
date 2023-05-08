package service

import "devops/src/model"

func GetUserInfoById(id uint) (*model.User, error) {
	db := GetPool()
	user := model.User{}
	if err := db.Table("user").Where("id=?", id).Find(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
