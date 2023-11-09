package nacosservice

import (
	"devops/src/common"
	"encoding/json"
	"fmt"
	"go.uber.org/zap/buffer"
)

const (
	nacosInstancePath = "/nacos/v1/ns/instance/list"
	nacosDownPath     = "/actuator/service-registry"
)

type Service struct {
	Hosts []Host `json:"hosts,omitempty"`
	Dom   string `json:"dom"`
	Name  string `json:"name"`
}

type Host struct {
	Ip          string `json:"ip"`
	Port        int    `json:"port"`
	Valid       bool   `json:"valid"`
	Healthy     bool   `json:"healthy"`
	Enabled     bool   `json:"enabled"`
	ClusterName string `json:"clusterName"`
}

func (h *Host) GetInstanceInfo() string {
	buf := buffer.Buffer{}
	buf.AppendString(h.Ip)
	buf.AppendString(":")
	buf.AppendInt(int64(h.Port))
	return buf.String()
}

func DownService(serviceName, ip string) (bool, error) {
	nacos := common.GetLocalConfigInstance().Nacos
	var request common.RequestInfo

	data := map[string]string{
		"serviceName": serviceName,
		"namespaceId": nacos.NamespaceId,
	}

	url := fmt.Sprintf("%s%s", nacos.Address, nacosInstancePath)
	request = &common.DefaultRequestInfo{
		Url:    url,
		Method: common.GET,
		Data:   data,
	}

	content, err := request.DoRequest()

	if err != nil {
		return false, err
	}

	var service Service
	err = json.Unmarshal(content, &service)
	if err != nil {
		return false, err
	}

	if service.Hosts == nil || len(service.Hosts) <= 0 {
		return true, nil
	}

	var foundHost *Host
	for _, h := range service.Hosts {
		if h.Ip == ip {
			foundHost = &h
			break
		}
	}

	if foundHost == nil {
		return true, nil
	}

	instance := foundHost.GetInstanceInfo()
	downUrl := fmt.Sprintf("http://%s%s", instance, nacosDownPath)
	headers := map[string]string{
		"Content-Type": "application/vnd.spring-boot.actuator.v2+json;charset=UTF-8",
	}
	info := map[string]string{
		"status": "DOWN",
	}

	jsonInfo, _ := json.Marshal(info)
	request = &common.RawRequestInfo{
		Url:     downUrl,
		Method:  common.POST,
		Headers: headers,
		Json:    string(jsonInfo),
	}

	_, err = request.DoRequest()
	if err != nil {
		return false, err
	}

	return true, nil
}
