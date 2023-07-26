package kubesphere

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	CONTAINER_SHELL_FORMAT string = "ws://%s/kapis/terminal.kubesphere.io/v1alpha2/namespaces/%s/pods/%s/exec?container=%s&shell=sh"
)

type OAuthInfo struct {
	Username string
	Password string
	Url      string
}

type K8sDeployInfo struct {
	AppName      string
	Replicas     int64
	ImageVersion string
}

func (d *K8sDeployInfo) GetImagePath() string {
	imageVersion := d.ImageVersion
	if imageVersion == "" {
		return ""
	}
	a := strings.Split(d.ImageVersion, ":")
	result := a[0]
	return result
}

func (d *K8sDeployInfo) GetImgVersion() string {
	imageVersion := d.ImageVersion
	if imageVersion == "" {
		return ""
	}
	a := strings.Split(d.ImageVersion, ":")
	if len(a) < 2 {
		return ""
	}

	return a[1]
}

type OAuthToken struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type ResourceInfos struct {
	Items      []ResourceInfo `json:"items"`
	TotalItems int            `json:"totalItems"`
}

type ResourceInfo struct {
	Kind       string                 `json:"kind"`
	ApiVersion string                 `json:"apiVersion"`
	Metadata   ResourceMeta           `json:"metadata"`
	Status     map[string]interface{} `json:"status"`
	Spec       map[string]interface{} `json:"spec"`
}

type YmlResourceInfo struct {
	Kind       string                 `yaml:"kind"`
	ApiVersion string                 `yaml:"apiVersion"`
	Metadata   YmlResourceMeta        `yaml:"metadata"`
	Spec       map[string]interface{} `yaml:"spec"`
}

type YmlResourceMeta struct {
	Name        string                 `yaml:"name"`
	Namespace   string                 `yaml:"namespace"`
	Labels      map[string]interface{} `yaml:"labels"`
	Annotations map[string]interface{} `yaml:"annotations"`
}

func (r *ResourceInfo) GetDeployName() string {
	return r.Metadata.Name
}

func (r *ResourceInfo) GetDeployInfo() *K8sDeployInfo {
	deployInfo := K8sDeployInfo{}
	appName := r.Metadata.Name
	deployInfo.AppName = appName
	num, exists := r.Spec["replicas"]
	if !exists {
		return nil
	}

	numStr := common.ToString(num)
	n, err := strconv.ParseFloat(numStr, 32)
	if err != nil {
		return nil
	}

	deployInfo.Replicas = int64(math.Ceil(n))
	template, exists := r.Spec["template"]
	if !exists {
		return &deployInfo
	}

	v, ok := template.(map[string]interface{})
	if !ok {
		return &deployInfo
	}

	spec, exists := v["spec"]
	if !exists {
		return &deployInfo
	}

	specMap, ok := spec.(map[string]interface{})
	if !ok {
		return &deployInfo
	}

	containers, exists := specMap["containers"]
	if !exists {
		return &deployInfo
	}

	cs, ok := containers.([]interface{})
	if !ok {
		return &deployInfo
	}
	container := cs[0]
	c, ok := container.(map[string]interface{})
	if !ok {
		return &deployInfo
	}
	currentImageVersion, exists := c["image"]
	if !exists {
		return &deployInfo
	}

	version, ok := currentImageVersion.(string)
	if !ok {
		return &deployInfo
	}

	deployInfo.ImageVersion = version
	return &deployInfo
}

type ResourceMeta struct {
	Name            string                 `json:"name"`
	Namespace       string                 `json:"namespace"`
	ResourceVersion string                 `json:"resourceVersion"`
	CreateTime      *time.Time             `json:"creationTimestamp"`
	DeleteTime      *time.Time             `json:"deletionTimestamp"`
	Labels          map[string]interface{} `json:"labels"`
	Annotations     map[string]interface{} `json:"annotations"`
}

type ResourceStatus struct {
	Phase      string               `json:"phase"`
	HostIP     string               `json:"hostIP"`
	PodIP      string               `json:"podIP"`
	Conditions []ResourceConditions `json:"conditions"`
}

type ResourceConditions struct {
	Type               string     `json:"type"`
	Status             string     `json:"status"`
	LastProbeTime      *time.Time `json:"lastProbeTime"`
	LastTransitionTime *time.Time `json:"lastTransitionTime"`
}

type DeployCallback func(num int)

func (auth *OAuthToken) GetOAuthToken() string {
	return auth.TokenType + " " + auth.AccessToken
}

var (
	authToken *OAuthToken
	lock      sync.Mutex
	timer     *time.Timer
	stopChan  chan bool
)

func GetTokenInstance() *OAuthToken {
	if authToken != nil {
		return authToken
	}
	lock.Lock()
	defer lock.Unlock()
	if authToken != nil {
		return authToken
	}
	localConfig := model.GetLocalConfigInstance()
	info := OAuthInfo{
		Username: localConfig.Kubesphere.Username,
		Password: localConfig.Kubesphere.Password,
		Url:      localConfig.Kubesphere.Url,
	}

	OAuth(info)
	go func() {
		for {
			select {
			case <-timer.C:
				OAuth(info)
			}
		}
	}()
	return authToken
}

const (
	// pod监控url
	PodMetricsInfoApiPathFormat = "%s/kapis/monitoring.kubesphere.io/v1alpha3/namespaces/%s/pods"
	// oauth获取token url
	OauthTokenPathFormat = "%s/oauth/token"
	// 获取资源信息 url
	ResourceInfosPathFormat = "%s/kapis/resources.kubesphere.io/v1alpha3/namespaces/%s/%s"

	// 获取具体资源信息的url
	ResourceInfoPathFormat = "%s/kapis/resources.kubesphere.io/v1alpha3/namespaces/%s/%s/%s"

	//重启发布
	RestartInfoPathFormat = "%s/apis/apps/v1/namespaces/%s/%s/%s"

	// 启动
	DeployPathFormat = "%s/apis/apps/v1/namespaces/%s/%s/%s"
	LogPathFormat    = "%s/api/v1/namespaces/%s/pods/%s/log"
	DeletePodFormat  = "%s/api/v1/namespaces/%s/pods/%s"
)

// 登录授权
func OAuth(info OAuthInfo) {
	log := logger.GetInstance()
	log.Info("refresh kubesphere token")
	urlPath := fmt.Sprintf(OauthTokenPathFormat, info.Url)
	data := map[string]string{
		"grant_type": "password",
		"username":   info.Username,
		"password":   info.Password,
	}

	headers := map[string]string{
		common.ContentType: common.ApplicationFormUrlEncoded,
		common.Accept:      common.ApplicationJson,
	}
	requestInfo := common.DefaultRequestInfo{
		Url:     urlPath,
		Method:  common.POST,
		Headers: headers,
		Data:    data,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error("fetch kubeSphere token cause error:" + err.Error() + "---token:" + string(bytes))
		resetTime(time.Second * 60)
		return
	}
	tmpAuthToken := &OAuthToken{}
	err = json.Unmarshal(bytes, tmpAuthToken)
	if err != nil {
		log.Error("parse token cause error:" + err.Error() + "---token:" + string(bytes))
		resetTime(time.Second * 60)
		return
	}

	authToken = tmpAuthToken
	var duration time.Duration
	if tmpAuthToken != nil && tmpAuthToken.ExpiresIn > 0 {
		//定时去更新token
		duration = time.Millisecond * time.Duration(authToken.ExpiresIn) * 250
	} else {
		duration = time.Second * 60 * 60 * 24
	}

	resetTime(duration)
}

func resetTime(duration time.Duration) {
	if timer != nil {
		timer.Reset(duration)
	} else {
		timer = time.NewTimer(duration)
	}
}

// 获取name的pod实例的监控
func GetPodMetricsInfos(namespace string, name string) {
	localConfig := model.GetLocalConfigInstance()
	url := fmt.Sprintf(PodMetricsInfoApiPathFormat, localConfig.Kubesphere.Url, namespace)
	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationFormUrlEncoded,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	data := map[string]string{
		"metrics_filter":   "pod_memory_usage",
		"resources_filter": name + ".*",
		"page":             "1",
		"limit":            "20",
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     url,
		Method:  common.GET,
		Headers: headers,
		Data:    data,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		return
	}

	fmt.Println(bytes)
}

/**
** 模糊查询
** namespace: 命名空间
** resources:资源类型  pods, service
** name: 过滤条件 string
** page
** labelSelector 按label过滤
 */
func GetResourceInfos(resources, name, labelSelect, page, limit, sortBy string) (*ResourceInfos, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	urlPath := fmt.Sprintf(ResourceInfosPathFormat, localConfig.Kubesphere.Url, namespace, resources)
	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationFormUrlEncoded,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	data := make(map[string]string)
	if name != "" {
		data["name"] = name
	}

	if labelSelect != "" {
		data["labelSelector"] = url.QueryEscape(labelSelect)
	}

	data["limit"] = limit
	data["page"] = page

	if sortBy != "" {
		data["sortBy"] = sortBy
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     urlPath,
		Method:  common.GET,
		Headers: headers,
		Data:    data,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("do request for GetResourceInfo namespace:%s,resource:%s,name:%s,page:%s,limit:%s cause error:%s", namespace, resources, name, page, limit, err.Error()))
		return nil, err
	}

	resourceInfos := ResourceInfos{}
	err = json.Unmarshal(bytes, &resourceInfos)
	if err != nil {
		log.Error(fmt.Sprintf("parse json namespace:%s,resource:%s,name:%s,page:%s,limit:%s cause error:%s", namespace, resources, name, page, limit, err.Error()))
		return nil, err
	}

	return &resourceInfos, nil
}

func GetPodInfos(resources, appName, sortBy string) (*ResourceInfos, error) {
	resource, err := GetResourceInfo(resources, appName)
	if err != nil {
		return nil, err
	}

	labelSelector := ""
	spec := resource.Spec
	if spec != nil {
		selectLabels, exists := spec["selector"]
		if exists {
			selectMap := selectLabels.(map[string]interface{})
			labelObjs, exists := selectMap["matchLabels"]
			if exists {
				labels := labelObjs.(map[string]interface{})
				for k, v := range labels {
					labelSelector = labelSelector + k + "=" + v.(string) + ","
				}
				size := len([]byte(labelSelector))
				labelSelector = labelSelector[0 : size-1]
			}
		}
	}

	return GetResourceInfos(common.DefaultPods, "", labelSelector, "1", "100", sortBy)
}

func Restart(resources, appName string, callback DeployCallback) (*ResourceInfo, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(RestartInfoPathFormat, localConfig.Kubesphere.Url, namespace, resources, appName)
	authToken := GetTokenInstance()
	headers := map[string]string{
		common.ContentType:   common.ApplicationPatchJson,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	startTime := map[string]string{
		"kubesphere.io/restartedAt": time.Now().Format("2006-01-02T15:04:05.999Z"),
	}

	ann := map[string]interface{}{
		"annotations": startTime,
	}

	meta := map[string]interface{}{
		"metadata": ann,
	}

	template := map[string]interface{}{
		"template": meta,
	}

	data := map[string]interface{}{
		"spec": template,
	}

	dataJson, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	requestInfo := common.RawRequestInfo{
		Url:     url,
		Method:  common.PATCH,
		Headers: headers,
		Json:    string(dataJson),
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("do request for Restart namespace:%s,name:%s cause error:%s", namespace, appName, err.Error()))
		return nil, err
	}

	resourceInfo := ResourceInfo{}
	err = json.Unmarshal(bytes, &resourceInfo)
	if err != nil {
		log.Error(fmt.Sprintf("parse for Restart namespace:%s,name:%s cause error:%s", namespace, appName, err.Error()))
		return nil, err
	}

	if callback != nil {
		go callback(3)
	}

	return &resourceInfo, nil
}

/**
** 精确查询
** namespace: 命名空间
** resources:资源类型  pods, service
** name: 过滤条件 string
 */
func GetResourceInfo(resources, name string) (*ResourceInfo, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(ResourceInfoPathFormat, localConfig.Kubesphere.Url, namespace, resources, name)
	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationFormUrlEncoded,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     url,
		Method:  common.GET,
		Headers: headers,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("do request for GetResourceInfo namespace:%s,resource:%s,name:%s cause error:%s", namespace, resources, name, err.Error()))
		return nil, err
	}

	resourceInfo := ResourceInfo{}
	err = json.Unmarshal(bytes, &resourceInfo)
	if err != nil {
		log.Error(fmt.Sprintf("parse json namespace:%s,resource:%s,name:%s cause error:%s---with bytes:%s", namespace, resources, name, err.Error(), string(bytes)))
		return nil, err
	}

	return &resourceInfo, nil
}

func GetDeployInfo(resources, name string) (*ResourceInfo, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(DeployPathFormat, localConfig.Kubesphere.Url, namespace, resources, name)
	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationFormUrlEncoded,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     url,
		Method:  common.GET,
		Headers: headers,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("do request for GetResourceInfo namespace:%s,name:%s cause error:%s", namespace, name, err.Error()))
		return nil, err
	}

	result := map[string]interface{}{}
	json.Unmarshal(bytes, &result)

	msg, exists := result["message"]
	if exists {
		return nil, common.OpsError(msg.(string))
	}

	resourceInfo := ResourceInfo{}
	err = json.Unmarshal(bytes, &resourceInfo)
	if err != nil {
		log.Error(fmt.Sprintf("parse json namespace:%s,name:%s cause error:%s", namespace, name, err.Error()))
		return nil, err
	}

	return &resourceInfo, nil
}

func Deploy(resources, name, jsonData string) (*ResourceInfo, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(DeployPathFormat, localConfig.Kubesphere.Url, namespace, resources, name)
	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationJson,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	requestInfo := common.RawRequestInfo{
		Url:     url,
		Method:  common.PUT,
		Headers: headers,
		Json:    jsonData,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error(fmt.Sprintf("do request for GetResourceInfo namespace:%s,name:%s cause error:%s", namespace, name, err.Error()))
		return nil, err
	}

	resourceInfo := ResourceInfo{}
	err = json.Unmarshal(bytes, &resourceInfo)
	if err != nil {
		log.Error(fmt.Sprintf("parse json namespace:%s,name:%s cause error:%s", namespace, name, err.Error()))
		return nil, err
	}

	return &resourceInfo, nil
}

func DeployApp(resources, appName, imageVersion string, replicas int64, callback DeployCallback) (*ResourceInfo, error) {
	if appName == "" {
		return nil, common.OpsError("应用名称为空")
	}
	resourceInfo, err := GetDeployInfo(resources, appName)
	if err != nil {
		return nil, err
	}

	if resourceInfo == nil {
		return nil, common.OpsError("获取资源信息为空，请检查")
	}

	var diff = false
	var diffNum float64 = 0
	num, exists := resourceInfo.Spec["replicas"]
	if !exists {
		return nil, common.OpsError("副本不存在")
	}

	n := num.(float64)
	rn := float64(replicas)
	if replicas >= 0 {
		if rn != n {
			diff = true
			diffNum = math.Abs(rn - n)
		}
		resourceInfo.Spec["replicas"] = replicas
	} else {
		diffNum = n
	}

	resourceInfo.Status = nil
	template, exists := resourceInfo.Spec["template"]
	if !exists {
		return nil, common.OpsError("容器信息不存在")
	}

	v, ok := template.(map[string]interface{})
	if !ok {
		return nil, common.OpsError("模板不匹配")
	}

	spec, exists := v["spec"]
	if !exists {
		return nil, common.OpsError("模板不匹配")
	}

	specMap, ok := spec.(map[string]interface{})
	if !ok {
		return nil, common.OpsError("类型转换出错")
	}

	containers, exists := specMap["containers"]
	if !exists {
		return nil, common.OpsError("容器不存在")
	}

	cs, ok := containers.([]interface{})
	if !ok {
		return nil, common.OpsError("容器数组不对")
	}

	if len(cs) <= 0 {
		return nil, common.OpsError("数组为空")
	}

	container := cs[0]
	c, ok := container.(map[string]interface{})
	if !ok {
		return nil, common.OpsError("容器类型不对")
	}

	if imageVersion != "" {
		i := c["image"]
		if i != imageVersion {
			diff = true
		}
		c["image"] = imageVersion
	}

	jsonData, err := json.Marshal(resourceInfo)
	if err != nil {
		return nil, err
	}

	r, e := Deploy(resources, appName, string(jsonData))

	if e != nil {
		return nil, e
	}

	if diff && callback != nil {
		go callback(int(math.Floor(diffNum)))
	}

	return r, nil
}

func GetPodsLogs(podName, containerName, tailLine, follow string) ([]byte, error) {
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(LogPathFormat, localConfig.Kubesphere.Url, namespace, podName)

	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationJson,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	data := map[string]string{
		"container":  containerName,
		"tailLines":  tailLine,
		"follow":     follow,
		"timestamps": "false",
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     url,
		Method:  common.GET,
		Headers: headers,
		Data:    data,
	}

	return requestInfo.DoRequest()
}

func DeletePod(podName string) (*ResourceInfo, error) {
	log := logger.GetInstance()
	localConfig := model.GetLocalConfigInstance()
	namespace := localConfig.Kubesphere.Namespace
	url := fmt.Sprintf(DeletePodFormat, localConfig.Kubesphere.Url, namespace, podName)

	authToken := GetTokenInstance()

	headers := map[string]string{
		common.ContentType:   common.ApplicationJson,
		common.Accept:        common.ApplicationJson,
		common.AUTHORIZATION: authToken.GetOAuthToken(),
	}

	requestInfo := common.DefaultRequestInfo{
		Url:     url,
		Method:  common.DELETE,
		Headers: headers,
	}

	bytes, err := requestInfo.DoRequest()

	if err != nil {
		log.Error(fmt.Sprintf("delete pods namespace:%s,podName:%s cause error:%s", namespace, podName, err.Error()))
		return nil, err
	}

	resourceInfo := ResourceInfo{}
	err = json.Unmarshal(bytes, &resourceInfo)
	if err != nil {
		log.Error(fmt.Sprintf("parse json for delete pods namespace:%s,podName:%s cause error:%s", namespace, podName, err.Error()))
		return nil, err
	}

	return &resourceInfo, nil
}

func ExecContainerShell(podName, containerName string) (*websocket.Conn, *http.Response, error) {
	config := model.GetLocalConfigInstance()
	url := config.Kubesphere.Url
	host := strings.ReplaceAll(url, "http://", "")
	host = strings.ReplaceAll(host, "https://", "")
	targetWs := fmt.Sprintf(CONTAINER_SHELL_FORMAT, host, config.Kubesphere.Namespace, podName, containerName)
	authToken := GetTokenInstance()

	headers := map[string][]string{
		common.AUTHORIZATION: []string{authToken.GetOAuthToken()},
	}

	dialer := websocket.Dialer{
		Proxy:             http.ProxyFromEnvironment,
		EnableCompression: true,
	}
	targetConn, resp, err := dialer.Dial(targetWs, headers)
	if err != nil {
		return nil, nil, err
	}
	return targetConn, resp, nil
}
