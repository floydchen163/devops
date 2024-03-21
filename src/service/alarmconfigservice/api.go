package alarmconfigservice

import "devops/src/dao/alarmconfigdao"

func SaveOrUpdate(config alarmconfigdao.AlarmConfig, selects ...string) (bool, error) {
	appName := config.AppName
	alarmConfigs, err := alarmconfigdao.SearchByAppNames([]string{appName})
	if err != nil {
		return false, err
	}

	exists := true
	if alarmConfigs == nil || len(alarmConfigs) <= 0 {
		exists = false
	}

	if exists {
		alarmconfigdao.EditConfig(&config, selects...)
	} else {
		alarmconfigdao.AddConfig(&config)
	}
	return true, nil
}

func EnableAlarm(appName string, enable bool) (bool, error) {
	config := alarmconfigdao.AlarmConfig{
		AppName: appName,
		Enable:  enable,
	}
	return SaveOrUpdate(config, "enable")
}
