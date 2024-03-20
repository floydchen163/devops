package deploylogdao

import (
	"devops/src/dao/commondao"
	"time"
)

const (
	DeployLogTab = "deploy_log"
)

func AddDeployLog(log *DeployLog) (uint, error) {
	db := commondao.GetPool()
	if err := db.Table(DeployLogTab).Create(log).Error; err != nil {
		return 0, err
	}
	return log.Id, nil
}

func DeleteDeployLogs(before *time.Time) (int64, error) {
	db := commondao.GetPool()
	records := db.Exec("delete from "+DeployLogTab+" where gmt_create < ?", before)
	if records.Error != nil {
		return 0, records.Error
	}

	return records.RowsAffected, nil
}

func SearchByAppNames(appNames []string, timeBefore *time.Time) (map[string]map[string]byte, error) {
	db := commondao.GetPool()
	var deployLogs []DeployLog
	records := db.Table(DeployLogTab).Where("app_name in ? and gmt_create > ?", appNames, timeBefore).Find(&deployLogs)
	if records.Error != nil {
		return nil, records.Error
	}

	result := make(map[string]map[string]byte, 0)
	if records.RowsAffected <= 0 {
		return result, nil
	}

	for _, item := range deployLogs {
		m, ok := result[item.AppName]
		if !ok {
			m = make(map[string]byte, 0)
			result[item.AppName] = m
		}

		b, ok := m[item.Instance]
		if !ok {
			b = 0x01
			m[item.Instance] = b
		}
	}

	return result, nil
}
