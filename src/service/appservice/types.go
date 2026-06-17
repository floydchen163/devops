package appservice

import (
	"crypto/md5"
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/deploylogdao"
	"devops/src/dao/healthstatusdao"
	"devops/src/service/appfileservice"
	"devops/src/service/dockerservice/dockerproxy"
	"devops/src/service/healthservice"
	"devops/src/service/nacosservice"
	"devops/src/service/noticeservice"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type AppTemplateVO struct {
	Id                uint                           `json:"id"`
	AppId             uint                           `json:"appId" validate:"required"`
	AppName           string                         `json:"appName" validate:"required"`
	ServiceName       string                         `json:"serverName"`
	Shell             string                         `json:"shell"`
	Image             string                         `json:"image" validate:"required"`
	Mounts            []appdao.MountInfo             `json:"mounts,omitempty"`
	HealthCheckPath   string                         `json:"healthCheckPath" validate:"required"`
	HealthCheckType   *int                           `json:"healthCheckType" validate:"required"`
	HealthConfig      *appdao.HealthConfigVO         `json:"healthConfig,omitempty"`
	HealthEnable      bool                           `json:"healthEnable"`
	HealthCheckUrl    string                         `json:"healthCheckUrl" validate:"required"`
	Ports             []appdao.PortInfo              `json:"ports,omitempty"`
	NetworkMode       string                         `json:"networkMode" validate:"required"`
	StopWait          *int                           `json:"stopWait,omitempty" validate:"required"`
	HasSeq            bool                           `json:"HasSeq"`
	Envs              map[string]string              `json:"envs,omitempty"`
	RestartPolicy     string                         `json:"restartPolicy" validate:"required"`
	Cpus              *float32                       `json:"cpus,omitempty"`
	Memory            *int                           `json:"memory,omitempty"`
	GmtCreate         string                         `json:"gmtCreate,omitempty"`
	GmtModified       string                         `json:"gmtModified,omitempty"`
	AppFileConfigList []appfileservice.AppFileConfig `json:"appFileConfigList,omitempty"`
	ConfigList        []appfileservice.AppFileConfig `json:"configList,omitempty"`
	Privileged        bool                           `json:"privileged"`
	User              string                         `json:"user"`
	CmdEnabled        bool                           `json:"cmdEnabled"`
	CmdText           string                         `json:"cmdText"`
	CmdArgs           string                         `json:"cmdArgs"`
}

func (at *AppTemplateVO) GetEnvs() string {
	envs := at.Envs
	if envs == nil || len(envs) <= 0 {
		return ""
	}

	bytes, err := json.Marshal(envs)
	if err != nil {
		log.Error(fmt.Sprintf("marshal env text %s cause error:%v", envs, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetPorts() string {
	ports := at.Ports
	if ports == nil || len(ports) <= 0 {
		return ""
	}

	if at.NetworkMode == "host" {
		return ""
	}

	bytes, err := json.Marshal(ports)
	if err != nil {
		log.Error(fmt.Sprintf("marshal port text %s cause error:%v", ports, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetMount() string {
	mounts := at.Mounts
	if mounts == nil || len(mounts) <= 0 {
		return ""
	}

	bytes, err := json.Marshal(mounts)
	if err != nil {
		log.Error(fmt.Sprintf("marshal mount text %s cause error:%v", mounts, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) GetHealthConfig() string {
	if !at.HealthEnable {
		return ""
	}

	hc := at.HealthConfig
	if hc == nil || (*hc == appdao.HealthConfigVO{}) {
		return ""
	}

	bytes, err := json.Marshal(hc)
	if err != nil {
		log.Error(fmt.Sprintf("marshal healthConfig text %s cause error:%v", hc, err))
		return ""
	}

	return string(bytes)
}

func (at *AppTemplateVO) IsHost() bool {
	return at.NetworkMode == "host"
}

func (at *AppTemplateVO) GetHealthUrl(ip string) string {
	path := at.HealthCheckPath
	port := at.HealthCheckUrl
	var url = ""
	if strings.Trim(path, " ") == "/" {
		url = fmt.Sprintf("http://%s:%s", ip, port)
	} else {
		url = fmt.Sprintf("http://%s:%s%s", ip, port, path)
	}

	return url
}

type Host struct {
	Ip      string `json:"ip"`
	Status  int    `json:"status"`
	Healthy bool   `json:"healthy"`
}

type AppVO struct {
	Id              uint   `json:"id"`
	AppName         string `json:"appName"`
	ServiceLineName string `json:"serviceLineName"`
	ServiceLineId   uint   `json:"serviceLineId"`
	ServiceName     string `json:"serviceName"`
	Hosts           []Host `json:"hosts,omitempty"`
	GmtCreate       string `json:"gmtCreate"`
	GmtModified     string `json:"gmtModified"`
}

// 实例检测类
type InstanceCheckOperator struct {
	AppName         string
	Ip              string
	Port            int
	NodeUrl         string
	ContainerId     string
	HealthCheckPath string
	HealthCheckType int
	CheckProcessors []CheckProcessor
}

func (op *InstanceCheckOperator) fetchHealthCheckUrl() string {
	return fmt.Sprintf("http://%s:%d%s", op.Ip, op.Port, op.HealthCheckPath)
}

func (op *InstanceCheckOperator) fetchInstance() string {
	return fmt.Sprintf("%s:%d", op.Ip, op.Port)
}

func (op *InstanceCheckOperator) fetchIp() string {
	return op.Ip
}

func (op *InstanceCheckOperator) Check() (int, error) {
	url := op.fetchHealthCheckUrl()
	healthChecker := healthservice.CreateHealthChecker(uint(op.HealthCheckType), url)
	success, err := healthChecker.Check()
	if err != nil {
		// 再次检查，防止网络抖动
		success, err = healthChecker.Check()
	}
	result := common.CheckSuccessStatus
	if success {
		result = common.CheckSuccessStatus
	} else {
		result = common.CheckFailStatus
	}
	if err != nil || !success {
		// 防止重启同时心跳检测的情况。
		log.Info(fmt.Sprintf("---do check app:%s,ip:%s,check fail,err:%v", op.AppName, op.Ip, err))
		tenMinBefore := time.Now().Add(-10 * time.Minute)
		deployLogMap, err := deploylogdao.SearchByAppNames([]string{op.AppName}, &tenMinBefore)
		ipMap, ok := deployLogMap[op.AppName]
		if ok {
			_, ok = ipMap[op.Ip]
			if ok {
				result = common.CheckSuccessStatus
				return result, nil
			}
		}

		dockerOperator := dockerproxy.CreateOperator(op.NodeUrl)
		container, newErr := dockerOperator.Inspect(op.ContainerId)
		if newErr != nil {
			tt := newErr.Error()
			// 没有该容器，跳过错误，等待同步后再提示
			if strings.Index(strings.ToLower(tt), "no such container") != -1 {
				result = common.CheckSuccessStatus
				return result, nil
			} else {
				return result, newErr
			}
		}

		// 需要重启
		if container.State.Running {
			result = common.CheckRestartStatus
			return result, err
		}
	}

	return result, err
}

type CheckFilter interface {
	DoFilter() bool
}

type DeployCheckFilter struct {
	AppName string
}

type EnableCheckFilter struct {
	Enable bool
}

func (d *EnableCheckFilter) DoFilter() bool {
	return d.Enable
}

func (d *DeployCheckFilter) DoFilter() bool {
	return false
}

type CheckProcessor interface {
	PreCallback() bool

	// check后处理
	// checkStatus 1: 健康检查通过 -1 健康检查失败 -2 健康检查需要重启
	Callback(checkStatus int, err error) bool
}

type NacosDownProcessor struct {
	AppName string
	Ip      string
}

func (np *NacosDownProcessor) PreCallback() bool {
	return true
}

func (np *NacosDownProcessor) Callback(checkStatus int, err error) bool {
	if checkStatus == common.CheckSuccessStatus {
		return true
	}

	nacos := common.GetLocalConfigInstance().Nacos
	nacosAddr := nacos.Address
	namespace := nacos.NamespaceId

	app, err := appdao.GetAppByName(np.AppName)
	if err != nil {
		// 忽略错误，继续执行
		return true
	}

	serverName := app.ServiceName
	if !serverName.Valid || serverName.String == "" {
		// 忽略错误，继续执行
		return true
	}

	_, err = nacosservice.DownService(nacosAddr, namespace, serverName.String, np.Ip)
	return true
}

type PhoneAlarmProcessor struct {
	AppName   string
	Receivers []string
	Enable    bool
}

func (pap *PhoneAlarmProcessor) PreCallback() bool {
	return true
}

func (pap *PhoneAlarmProcessor) Callback(checkStatus int, err error) bool {
	if !pap.Enable {
		return true
	}

	if checkStatus == common.CheckSuccessStatus {
		return true
	}
	receivers := pap.Receivers
	if len(receivers) <= 0 {
		return true
	}

	headers := map[string]string{
		"Accept":       "application/json",
		"Content-Type": "application/json",
	}

	alarmContent := fmt.Sprintf("应用%s健康检查不过", pap.AppName)
	for _, phone := range receivers {
		var contents = []string{
			"健康检查",
			alarmContent,
		}
		params := map[string]interface{}{
			"busiOrderId":  "itOps",
			"calleeNumber": phone,
			"source":       1,
			"callChannel":  2,
			"userName":     "运维开发",
			"ttsCode":      "TTS_225980138",
			"dept":         "运维部门",
			"paramList":    contents,
		}

		jsonStr, _ := json.Marshal(params)
		buf := strings.Builder{}
		buf.Write(jsonStr)
		buf.Write([]byte("844e7bf4-4698-420e-9e65-8bd5a92a4aee"))
		sign := md5.Sum([]byte(buf.String()))
		s := fmt.Sprintf("%x", sign)
		url := fmt.Sprintf("%s/notice/inner/voice/call?noticeAppId=%s&noticeSign=%s", "https://fenhaola.lyzhyun.com", "ops", s)
		request := &common.RawRequestInfo{
			Url:     url,
			Headers: headers,
			Json:    string(jsonStr),
			Method:  common.POST,
		}

		request.DoRequest()
	}

	return true
}

type DingtalkAlarmProcessor struct {
	AppName   string
	Token     string
	Receivers string
	Instance  string
}

func (dingtalk *DingtalkAlarmProcessor) PreCallback() bool {
	return true
}

func (dingtalk *DingtalkAlarmProcessor) getMsgContent(msg string) string {
	var st strings.Builder
	st.WriteString("## 服务健康检查")
	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(dingtalk.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 服务实例：")
	st.WriteString(dingtalk.Instance)
	st.WriteString("\r\n")
	st.WriteString("#### 服务时间：")
	st.WriteString(time.Now().Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	st.WriteString("#### 错误信息：")
	st.WriteString(msg)
	st.WriteString("\r\n")
	return st.String()
}

func (dingtalk *DingtalkAlarmProcessor) Callback(checkStatus int, err error) bool {
	if checkStatus == common.CheckSuccessStatus {
		return true
	}

	var msg = ""
	if err != nil {
		msg = err.Error()
	} else {
		msg = "健康检查不通过"
	}
	msgContent := dingtalk.getMsgContent(msg)
	msgVO := noticeservice.MsgVO{
		Title: "健康检查-发布",
		Msg:   msgContent,
		Token: dingtalk.Token,
	}

	// 发送钉钉提醒
	config := common.GetLocalConfigInstance()
	if config.Ding.Enable {
		noticeservice.AddMsg(msgVO)
	}

	return true
}

type DockerRestartProcessor struct {
	AppName     string
	Instance    string
	Url         string
	ContainerId string
	Restart     bool
}

func (op *DockerRestartProcessor) PreCallback() bool {
	return true
}

func (op *DockerRestartProcessor) Callback(checkStatus int, err error) bool {
	if !op.Restart {
		return true
	}

	if checkStatus != common.CheckRestartStatus {
		return true
	}
	// 频率处理
	now := time.Now()
	oneMonthBefore := now.Add(-30 * 24 * time.Hour)
	deploylogdao.DeleteDeployLogs(&oneMonthBefore)
	log := deploylogdao.DeployLog{
		AppName:     op.AppName,
		Instance:    op.Instance,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	deploylogdao.AddDeployLog(&log)
	dockerOperator := dockerproxy.CreateOperator(op.Url)
	success, err := dockerOperator.Restart(op.ContainerId)
	if err != nil {
		return false
	}
	return success
}

type MulitProcessor struct {
	Enable     bool
	Processors []CheckProcessor
}

func (op *MulitProcessor) PreCallback() bool {
	return op.Enable
}

func (op *MulitProcessor) Callback(checkStatus int, err error) bool {
	if len(op.Processors) > 0 {
		for _, processor := range op.Processors {
			processor.Callback(checkStatus, err)
		}
	}
	return true
}

type RecordProcessor struct {
	AppName  string
	Instance string
}

func (op *RecordProcessor) PreCallback() bool {
	return true
}

func (op *RecordProcessor) Callback(checkStatus int, err error) bool {
	dbHealthStatus, _ := healthstatusdao.LoadByAppNameAndInstance(op.AppName, op.Instance)
	now := time.Now()
	if dbHealthStatus == nil {
		dbHealthStatus = &healthstatusdao.HealthStatus{
			AppName:      op.AppName,
			Instance:     op.Instance,
			HealthStatus: checkStatus == common.CheckSuccessStatus,
			GmtCreate:    &now,
			GmtModified:  &now,
		}
		_, err = healthstatusdao.AddHealthStatus(dbHealthStatus)
	} else {
		dbHealthStatus.GmtModified = &now
		dbHealthStatus.HealthStatus = checkStatus == common.CheckSuccessStatus
		_, err = healthstatusdao.UpdateHealthStatus(dbHealthStatus, "gmt_modified", "health_status", "id")
	}
	if err != nil {
		log.Info(fmt.Sprintf("check record cause error:%v", err))
	}

	return true
}

// 应用检测类
type AppCheckOperator struct {
	AppId                   uint
	AppName                 string
	HealthCheckPath         string
	HealthCheckType         int
	HealthPort              int
	Filters                 []CheckFilter
	InstancesCheckOperators []InstanceCheckOperator
}

func (op *AppCheckOperator) AddFilter(filter CheckFilter) {
	op.Filters = append(op.Filters, filter)
}

func (op *AppCheckOperator) Check() bool {
	instanceOperators := op.InstancesCheckOperators
	filters := op.Filters
	if len(instanceOperators) <= 0 {
		log.Info(fmt.Sprintf("skip health check for %s", op.AppName))
		return true
	}

	if len(filters) > 0 {
		for _, item := range op.Filters {
			filter := item
			if !filter.DoFilter() {
				log.Info(fmt.Sprintf("health check is skip for:%v", filter))
				return false
			}
		}
	}

	result := true
	for _, instanceOp := range instanceOperators {
		processors := instanceOp.CheckProcessors
		if len(processors) > 0 {
			for _, i := range processors {
				pr := i.PreCallback()
				if !pr {
					return false
				}
			}
		}

		log.Info(fmt.Sprintf("begin health check for appName:%s---instance:%s:%d", instanceOp.AppName, instanceOp.Ip, instanceOp.Port))
		status, err := instanceOp.Check()
		if len(processors) > 0 {
			for _, i := range processors {
				pr := i.Callback(status, err)
				if !pr {
					return false
				}
			}
		}
		result = result && status == common.CheckSuccessStatus
	}
	return result
}

type InstanceDTO struct {
	Ip     string `json:"ip"`
	Port   int    `json:"port"`
	Status bool   `json:"status"`
}

type AlarmConfigDTO struct {
	Id         uint   `json:"id"`
	AppName    string `json:"appName"`
	Enable     bool   `json:"enable"`
	AlarmToken string `json:"alarmToken"`
	Receivers  string `json:"receivers"`
	Restart    bool   `json:"restart"`
}

func (dto *InstanceDTO) GetInstance() string {
	return fmt.Sprintf("%s:%d", dto.Ip, dto.Port)
}

type AppCheckDTO struct {
	AppId       uint            `json:"appId"`
	AppName     string          `json:"appName"`
	ServiceName string          `json:"serviceName,omitempty"`
	HealthPath  string          `json:"healthPath"`
	HealthType  int             `json:"healthType"`
	Port        string          `json:"port"`
	Instances   []InstanceDTO   `json:"instances"`
	GmtModified string          `json:"gmtModified"`
	Enable      bool            `json:"enable"`
	AlarmConfig *AlarmConfigDTO `json:"alarmConfig,omitempty"`
}
