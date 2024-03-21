package healthstatusdao

import (
	"devops/src/dao/commondao"
	"gorm.io/gorm/clause"
)

const (
	HealthStatusTab = "health_status"
)

func AddHealthStatus(healthStatus *HealthStatus) (uint, error) {
	db := commondao.GetPool().Table(HealthStatusTab)
	err := db.Create(healthStatus).Error
	if err != nil {
		return 0, err
	}

	return healthStatus.Id, nil
}

func UpdateHealthStatuses(healthStatuses []HealthStatus, selects []string) (bool, error) {
	db := commondao.GetPool().Table(HealthStatusTab)

	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns(selects),
	}).Create(&healthStatuses).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func UpdateHealthStatus(healthStatus *HealthStatus, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(HealthStatusTab)
	if selects != nil && len(selects) > 0 {
		db.Select(selects)
	}
	err := db.Where("id=?", healthStatus.Id).UpdateColumns(healthStatus).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func LoadByAppNameAndInstance(appName, instance string) (*HealthStatus, error) {
	var healthStatus HealthStatus
	db := commondao.GetPool().Table(HealthStatusTab)
	re := db.Where("app_name=? and instance=?", appName, instance).Find(&healthStatus)
	if re.Error != nil {
		return nil, re.Error
	}
	if re.RowsAffected == 0 {
		return nil, nil
	}

	return &healthStatus, nil
}

func SearchByAppNames(appNames []string) ([]HealthStatus, error) {
	db := commondao.GetPool().Table(HealthStatusTab)
	var healthStatuses []HealthStatus
	re := db.Where("app_name in ?", appNames).Find(&healthStatuses)
	if re.Error != nil {
		return nil, re.Error
	}

	if re.RowsAffected <= 0 {
		return nil, nil
	}

	return healthStatuses, nil
}
