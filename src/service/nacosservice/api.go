package nacosservice

import (
	"devops/src/common"
	"devops/src/logger"
	"encoding/json"
	"fmt"
	"go.uber.org/zap/buffer"
)

const (
	nacosInstancePath = "/nacos/v1/ns/instance/list"
	nacosDownPath     = "/actuator/service-registry"
	nacosDownPath2    = "/actuator/serviceregistry"
)

var log = logger.GetInstance()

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

func DownService(address, namespace, serviceName, ip string) (bool, error) {
	var request common.RequestInfo

	data := map[string]string{
		"serviceName": serviceName,
		"namespaceId": namespace,
	}

	url := fmt.Sprintf("%s%s", address, nacosInstancePath)
	request = &common.DefaultRequestInfo{
		Url:    url,
		Method: common.GET,
		Data:   data,
	}

	log.Info(fmt.Sprintf("begin fetch info for address:[%s],service:[%s],namespace:[%s],nodeIp:[%s]", address, serviceName, namespace, ip))
	content, err := request.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("fetch info for service:%s namespace:%s cause error:%v", serviceName, namespace, err))
		return false, err
	}

	var service Service
	err = json.Unmarshal(content, &service)
	if err != nil {
		log.Error(fmt.Sprintf("json parse for service:%s namespace:%s cause error:%v", serviceName, namespace, err))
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
		log.Error(fmt.Sprintf("not found service for:%s namespace:%s cause error:%v", serviceName, namespace, err))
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

	go func() {
		downUrl2 := fmt.Sprintf("http://%s%s", instance, nacosDownPath2)
		request2 := &common.RawRequestInfo{
			Url:     downUrl2,
			Method:  common.POST,
			Headers: headers,
			Json:    string(jsonInfo),
		}
		log.Info(fmt.Sprintf("call url:%s address:[%s],service:[%s],namespace:[%s],nodeIp:[%s]", downUrl2, address, serviceName, namespace, ip))
		request2.DoRequest()
	}()

	request = &common.RawRequestInfo{
		Url:     downUrl,
		Method:  common.POST,
		Headers: headers,
		Json:    string(jsonInfo),
	}

	log.Info(fmt.Sprintf("call url:%s address:[%s],service:[%s],namespace:[%s],nodeIp:[%s]", downUrl, address, serviceName, namespace, ip))
	request.DoRequest()
	return true, nil
}
