package healthservice

import (
	"devops/src/common"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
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

type TcpHealthChecker struct {
	Ip   string
	Port int
}

type HealthStatusResp struct {
	Status interface{} `json:"status,omitempty"`
}

type HostInfo struct {
	IP   string
	Port int
	Path string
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

func (tcp *TcpHealthChecker) Check() (bool, error) {
	host, port := tcp.Ip, tcp.Port
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	return true, nil
}

func CreateHealthChecker(checkType uint, url string) HealthChecker {
	var healthChecker HealthChecker
	if checkType == 1 {
		healthChecker = &UpHealthChecker{url}
	} else if checkType == 2 {
		healthChecker = &CodeHealthChecker{url}
	} else if checkType == 3 {
		h, err := ParseURLEnhanced(url)
		if err != nil {
			healthChecker = &CodeHealthChecker{url}
		} else {
			healthChecker = &TcpHealthChecker{Ip: h.IP, Port: h.Port}
		}
	}

	return healthChecker
}

func ParseURLEnhanced(rawURL string) (*HostInfo, error) {
	// 如果URL没有协议前缀，自动添加http://
	if !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("解析URL失败: %v", err)
	}

	host := u.Host
	if host == "" {
		return nil, fmt.Errorf("URL中缺少主机信息")
	}

	// 解析主机和端口
	ip, portStr, err := net.SplitHostPort(host)
	if err != nil {
		// 如果没有端口，使用默认端口
		ip = host
		switch u.Scheme {
		case "http":
			portStr = "80"
		case "https":
			portStr = "443"
		default:
			portStr = "80"
		}
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("端口格式错误: %v", err)
	}

	// 如果是域名，尝试解析为IP
	resolvedIP := ip
	if net.ParseIP(ip) == nil {
		// 是域名，不是IP地址
		addrs, err := net.LookupHost(ip)
		if err == nil && len(addrs) > 0 {
			resolvedIP = addrs[0] // 使用第一个IP地址
		}
		// 如果解析失败，仍然使用原始域名
	}

	return &HostInfo{
		IP:   resolvedIP,
		Port: port,
		Path: u.Path,
	}, nil
}
