package userlinedao

import (
	"devops/src/dao/commondao"
)

const UserServiceLineTab = "user_service_line"

func GetUserServiceLines(userIds []uint) (map[uint][]uint, error) {
	var data []UserServiceLine
	db := commondao.GetPool().Table(UserServiceLineTab)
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

func AddUserServiceLine(dos []UserServiceLine) (bool, error) {
	db := commondao.GetPool().Table(UserServiceLineTab)
	err := db.CreateInBatches(dos, len(dos)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func GetUserServiceLinesByUserId(userId uint) ([]uint, error) {
	var data []uint
	db := commondao.GetPool().Table(UserServiceLineTab)
	err := db.Raw("select service_line_id from "+UserServiceLineTab+" where user_id = ?", userId).Find(&data).Error
	if err != nil {
		return nil, err
	}
	return data, nil
}

func Exist(userId, serviceLineId uint) (bool, error) {
	db := commondao.GetPool().Table(UserServiceLineTab)
	var count int64
	err := db.Raw("select count(*) from "+UserServiceLineTab+" where user_id = ? and service_line_id = ?", userId, serviceLineId).Find(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func ExistUsers(serviceLineId uint64) (bool, error) {
	db := commondao.GetPool().Table(UserServiceLineTab)
	var count int64
	err := db.Raw("select count(*) from "+UserServiceLineTab+" where service_line_id = ?", serviceLineId).Find(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func DeleteByUserId(userId uint) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+UserServiceLineTab+" where user_id=?", userId).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func FetchUserIds(serviceLineId uint) ([]uint, error) {
	var data []uint
	db := commondao.GetPool().Table(UserServiceLineTab)
	records := db.Raw("select user_id from "+UserServiceLineTab+" where service_line_id = ?", serviceLineId).Find(&data)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return data, nil
}
