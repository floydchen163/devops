package userlineservice

import (
	"devops/src/model"
	"devops/src/service"
)

const UserServiceLineTab = "user_service_line"

func AddUserServiceLine(dos []model.UserServiceLine) (bool, error) {
	db := service.GetPool().Table(UserServiceLineTab)
	err := db.CreateInBatches(dos, len(dos)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func GetUserServiceLinesByUserId(userId uint) ([]uint, error) {
	var data []uint
	db := service.GetPool().Table(UserServiceLineTab)
	err := db.Raw("select service_line_id from "+UserServiceLineTab+" where user_id = ?", userId).Find(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}

func GetUserServiceLines(userIds []uint) (map[uint][]uint, error) {
	var data []model.UserServiceLine
	db := service.GetPool().Table(UserServiceLineTab)
	err := db.Where("user_id in ?", userIds).Find(&data).Error
	if err != nil {
		return nil, err
	}

	var resultMap = make(map[uint][]uint)
	for _, item := range data {
		userId := item.UserId
		serviceId := item.ServiceLineId
		_, exists := resultMap[userId]
		if !exists {
			list := make([]uint, 0)
			resultMap[userId] = list
		}
		resultMap[userId] = append(resultMap[userId], serviceId)
	}
	return resultMap, nil
}

func Exist(userId, serviceLineId uint) (bool, error) {
	db := service.GetPool().Table(UserServiceLineTab)
	var count int64
	err := db.Raw("select count(*) from "+UserServiceLineTab+" where user_id = ? and service_line_id = ?", userId, serviceLineId).Find(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func DeleteByUserId(userId uint) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from "+UserServiceLineTab+" where user_id=?", userId).Error
	if err != nil {
		return false, err
	}
	return true, nil
}
