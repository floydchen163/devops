package health

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"encoding/json"
	"fmt"
)

const (
	DELAY_ALARM_URL_FORMAT string = "%s/it/delay/config"
)

func DelayAlarm(serviceName string, num int) bool {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	delayAlarmUrl := fmt.Sprintf(DELAY_ALARM_URL_FORMAT, localConfig.Health.Url)
	headers := map[string]string{
		common.CONTENT_TYPE: common.APPLICATION_FORM_URLENCODED,
	}

	data := map[string]string{
		"serviceName": serviceName,
		"delayTime":   fmt.Sprintf("%d", 5*num),
		"namespaceId": "",
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     delayAlarmUrl,
		Data:    data,
		Headers: headers,
		Method:  common.POST,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error("do alarm delay cause error:" + err.Error())
		return false
	}

	result := map[string]interface{}{}
	json.Unmarshal(bytes, &result)

	success, exist := result["success"]
	if !exist {
		return false
	}

	return success.(bool)
}
