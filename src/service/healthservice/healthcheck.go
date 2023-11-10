package healthservice

import (
	"devops/src/common"
	"encoding/json"
	"fmt"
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
	Status *HealthStatusCode `json:"status,omitempty"`
}

type HealthStatusCode struct {
	Code string `json:"code"`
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

	var statusMap HealthStatusResp
	err = json.Unmarshal(bytes, &statusMap)
	if err != nil {
		return false, err
	}

	if statusMap.Status == nil {
		return false, common.OpsError("response status not found")
	}

	if statusMap.Status.Code == "UP" {
		return true, nil
	}

	return false, common.OpsError(fmt.Sprintf("response status is %s", statusMap.Status.Code))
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
