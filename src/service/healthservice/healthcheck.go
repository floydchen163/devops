package healthservice

import (
	"devops/src/common"
	"encoding/json"
	"fmt"
	"strings"
)

type HealthChecker interface {
	Check() (bool, error)
}

type UpHealthChecker struct {
	Url string
}

type CodeHealthChecker struct {
	Url string
}

type HealthStatusResp struct {
	Status interface{} `json:"status,omitempty"`
}

func (up *UpHealthChecker) Check() (bool, error) {
	var requestInfo common.RequestInfo
	requestInfo = &common.DefaultRequestInfo{
		Url:    up.Url,
		Method: common.GET,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		return false, err
	}

	var statusResp HealthStatusResp
	err = json.Unmarshal(bytes, &statusResp)
	if err != nil {
		return false, err
	}

	result := GetUpInfo(&statusResp)

	if strings.ToLower(result) == "up" {
		return true, nil
	}

	return false, common.OpsError(fmt.Sprintf("response status is %s", result))
}

// 不同的版本返回的结构不一样
// "{\"details\":{},\"status\":{\"code\":\"UP\",\"description\":\"\"}}"
// "{\"status\":\"UP\"}"
func GetUpInfo(resp *HealthStatusResp) string {
	var result = ""
	status := resp.Status
	switch status.(type) {
	case string:
		result = status.(string)
		break
	case map[string]interface{}:
		sm := status.(map[string]interface{})
		o, exists := sm["code"]
		if exists {
			result = o.(string)
		}
		break
	default:
	}

	return result
}

func (code *CodeHealthChecker) Check() (bool, error) {
	var requestInfo common.RequestInfo
	requestInfo = &common.DefaultRequestInfo{
		Url:    code.Url,
		Method: common.GET,
	}

	status, err := requestInfo.DoRequestWithCode()
	if err != nil {
		return false, err
	}

	return status == 200, nil
}

func CreateHealthChecker(checkType uint, url string) HealthChecker {
	var healthChecker HealthChecker
	if checkType == 1 {
		healthChecker = &UpHealthChecker{url}
	} else if checkType == 2 {
		healthChecker = &CodeHealthChecker{url}
	}

	return healthChecker
}
