package alarmconfigdao

import "devops/src/dao/commondao"

var AlarmConfigTab = "alarm_config"

func AddConfig(config *AlarmConfig) (uint, error) {
	db := commondao.GetPool()
	tab := db.Table(AlarmConfigTab)
	err := tab.Create(config).Error
	if err != nil {
		return 0, err
	}

	return config.Id, nil
}

func EditConfig(config *AlarmConfig, selects ...string) (bool, error) {
	db := commondao.GetPool()
	tab := db.Table(AlarmConfigTab)
	if len(selects) > 0 {
		tab = tab.Select(selects)
	}
	record := tab.Where("app_name=?", config.AppName).UpdateColumns(config)
	if record.Error != nil {
		return false, record.Error
	}
	return true, nil
}

func SearchByAppNames(appNames []string) ([]AlarmConfig, error) {
	db := commondao.GetPool()
	tab := db.Table(AlarmConfigTab)
	var alarmConfigs []AlarmConfig
	records := tab.Where("app_name in ?", appNames).Find(&alarmConfigs)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}

	return alarmConfigs, nil
}

func SearchByAppNameMap(appNames []string) (map[string]AlarmConfig, error) {
	alarmConfigs, err := SearchByAppNames(appNames)
	if err != nil {
		return nil, err
	}
	result := make(map[string]AlarmConfig, 0)
	if len(alarmConfigs) <= 0 {
		return result, nil
	}

	for _, e := range alarmConfigs {
		result[e.AppName] = e
	}

	return result, nil
}
