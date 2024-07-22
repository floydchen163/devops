package linedeploytimeconfigdao

import "devops/src/dao/commondao"

const ServiceLineDeployTimeConfigTab = "service_line_deploy_time_config"

func AddServiceLineDeployTimeConfig(deployTimeConfig *LineDeployTimeConfig) (uint64, error) {
	db := commondao.GetPool().Table(ServiceLineDeployTimeConfigTab)
	err := db.Create(deployTimeConfig).Error
	if err != nil {
		return 0, err
	}
	return deployTimeConfig.Id, nil
}

func FetchTimeConfigByLineId(lineId uint64) ([]LineDeployTimeConfig, error) {
	db := commondao.GetPool().Table(ServiceLineDeployTimeConfigTab)
	var timeConfigs []LineDeployTimeConfig
	records := db.Where("line_id=?", lineId).Order("line_id desc, week_day asc").Find(&timeConfigs)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected == 0 {
		return nil, nil
	}
	return timeConfigs, nil
}

func DeleteById(id uint64) (bool, error) {
	db := commondao.GetPool().Table(ServiceLineDeployTimeConfigTab)
	records := db.Where("id=?", id).Delete(LineDeployTimeConfig{})
	if records.Error != nil {
		return false, records.Error
	}
	return records.RowsAffected > 0, nil
}
