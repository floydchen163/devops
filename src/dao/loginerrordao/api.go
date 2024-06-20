package loginerrordao

import (
	"devops/src/dao/commondao"
	"devops/src/logger"
	"time"
)

const LoginErrorCountTab = "login_error_count"

var (
	log = logger.GetInstance()
)

func Delete(userId uint64) (bool, error) {
	db := commondao.GetPool()
	db.Exec("delete from "+LoginErrorCountTab+" where user_id = ?", userId)
	return true, nil
}

func Add(count *LoginErrorCount) (uint64, error) {
	db := commondao.GetPool()
	row := db.Table(LoginErrorCountTab).Create(count)
	if row.Error != nil {
		log.Error(row.Error)
		return 0, row.Error
	}
	return count.Id, nil
}

func Modify(count *LoginErrorCount, selects ...string) (bool, error) {
	db := commondao.GetPool()
	row := db.Table(LoginErrorCountTab).Where("user_id = ?", count.UserId).UpdateColumns(count)
	if selects != nil {
		row = row.Select(selects)
	}
	if row.Error != nil {
		log.Error(row.Error)
		return false, row.Error
	}
	return true, nil
}

func FetchTodayCountByUserId(userId uint64) (*LoginErrorCount, error) {
	db := commondao.GetPool()
	Loc, _ := time.LoadLocation("Asia/Shanghai")
	startTime, _ := time.ParseInLocation("2006-01-02", time.Now().Format("2006-01-02"), Loc)
	var count LoginErrorCount
	row := db.Table(LoginErrorCountTab).Where("user_id = ? and login_time = ?", userId, startTime).Find(&count)
	if row.Error != nil {
		log.Error(row.Error)
		return nil, row.Error
	}

	if row.RowsAffected <= 0 {
		return nil, nil
	}
	return &count, nil
}
