package kubephere

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/deploydao"
	"devops/src/dao/tagdao"
	"devops/src/dao/userlinedao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/deployservice"
	"devops/src/service/healthservice"
	"devops/src/service/kubesphere"
	"devops/src/service/tagservice"
	"devops/src/webapi/deploy"
	"devops/src/webapi/form"
	"encoding/json"
	"fmt"
	y2j "github.com/ghodss/yaml"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gopkg.in/yaml.v2"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ResourceInfoVO struct {
	Kind       string                  `json:"kind"`
	ApiVersion string                  `json:"apiVersion"`
	Metadata   kubesphere.ResourceMeta `json:"metadata"`
	Status     map[string]interface{}  `json:"status"`
	Spec       map[string]interface{}  `json:"spec"`
	Permission bool                    `json:"permission"`
}

type ResourceInfosVO struct {
	Items      []ResourceInfoVO `json:"items"`
	TotalItems int              `json:"totalItems"`
}

func GetK8sResources(c *gin.Context) {
	appName := c.Query("appName")
	label := c.Query("label")
	resource := c.Query("resource")
	if resource == "" {
		resource = "pods"
	}

	page := c.Query("pageNo")
	if page == "" {
		page = "1"
	}

	pageSize := c.Query("pageSize")
	if pageSize == "" {
		pageSize = "20"
	}

	sortBy := c.Query("sortBy")
	resources, err := kubesphere.GetResourceInfos(resource, appName, label, page, pageSize, sortBy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	result := ResourceInfosVO{}
	resourceInfos := resources.Items
	if resourceInfos == nil || len(resourceInfos) <= 0 {
		result.TotalItems = resources.TotalItems
		result.Items = []ResourceInfoVO{}
		c.JSON(http.StatusOK, common.SuccessData(result))
		return
	}

	userId := c.GetUint(common.ContextUserId)
	roleName := c.GetString(common.ContextRoleName)

	appMap := make(map[string]string)
	if roleName != common.DefaultAdmin {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}
	}

	resourceInfoVOs := []ResourceInfoVO{}
	for _, e := range resourceInfos {
		metaInfo := e.Metadata
		resourceVO := ResourceInfoVO{
			Kind:       e.Kind,
			ApiVersion: e.ApiVersion,
			Metadata:   metaInfo,
			Status:     e.Status,
			Spec:       e.Spec,
		}

		if roleName != common.DefaultAdmin {
			appName := metaInfo.Name
			_, ok := appMap[appName]
			if ok {
				resourceVO.Permission = true
			} else {
				resourceVO.Permission = false
			}
		} else {
			resourceVO.Permission = true
		}

		resourceInfoVOs = append(resourceInfoVOs, resourceVO)
	}

	result.TotalItems = resources.TotalItems
	result.Items = resourceInfoVOs
	c.JSON(http.StatusOK, common.SuccessData(result))
}

func GetK8sPods(c *gin.Context) {
	log := logger.GetInstance()
	resourcesStr := c.Query("resources")
	appName := c.Query("appName")
	app, err := appdao.GetAppByName(appName)
	var permission = false
	if err != nil {
		log.Info("get app by name cause error:" + err.Error())
	}

	roleName := c.GetString(common.ContextRoleName)
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		if app == nil {
			permission = false
		} else {
			serviceLineId := app.ServiceLineId
			userId := c.GetUint(common.ContextUserId)
			permission, err = userlinedao.Exist(userId, serviceLineId)
			if err != nil {
				c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
				return
			}
		}
	}

	sortBy := c.Query("sortBy")
	resources, err := kubesphere.GetPodInfos(resourcesStr, appName, sortBy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	result := ResourceInfosVO{}
	resourceInfos := resources.Items
	if resourceInfos == nil || len(resourceInfos) <= 0 {
		result.TotalItems = resources.TotalItems
		result.Items = []ResourceInfoVO{}
		c.JSON(http.StatusOK, common.SuccessData(result))
		return
	}

	resourceInfoVOs := []ResourceInfoVO{}
	for _, e := range resourceInfos {
		metaInfo := e.Metadata
		resourceVO := ResourceInfoVO{
			Kind:       e.Kind,
			ApiVersion: e.ApiVersion,
			Metadata:   metaInfo,
			Status:     e.Status,
			Spec:       e.Spec,
		}

		resourceVO.Permission = permission
		resourceInfoVOs = append(resourceInfoVOs, resourceVO)
	}

	result.TotalItems = resources.TotalItems
	result.Items = resourceInfoVOs
	c.JSON(http.StatusOK, common.SuccessData(result))
}

//重启应用
func RestartDeploy(c *gin.Context) {
	log := logger.GetInstance()
	appName := c.Query("appName")
	resources := c.Query("resources")
	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有重启应用["+appName+"]的权限"))
		return
	}

	callback := func(num int) {
		app, err := appdao.GetAppByName(appName)
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			healthservice.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err := kubesphere.Restart(resources, appName, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	log.Info(fmt.Sprintf("userId:%d execute restart app:%s at time:%s", userId, appName, time.Now().Format(common.DefaultTimeFormat)))
	c.JSON(http.StatusOK, common.SuccessData(*resource))
}

func ScaleApp(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := form.ScaleAppForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
		return
	}

	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	appName := deployForm.AppName
	app, _ := appdao.GetAppByName(appName)
	if app == nil {
		c.JSON(http.StatusOK, common.DefaultFail("App:"+appName+"不存在，请检查"))
		return
	}
	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有扩容["+appName+"]的权限"))
		return
	}

	var replicas int64 = -1
	replicasInput := deployForm.Replicas
	if replicasInput != "" && common.IsNum(replicasInput) {
		repNum, _ := strconv.ParseInt(replicasInput, 0, 64)
		if repNum >= 0 {
			replicas = repNum
		}
	} else {
		c.JSON(http.StatusOK, common.DefaultFail("实例数格式不正确，请检查!"))
		return
	}

	if replicas > 8 {
		c.JSON(http.StatusOK, common.DefaultFail("实例数不能超过8个"))
		return
	}

	callback := func(num int) {
		app, err := appdao.GetAppByName(appName)
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			healthservice.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err := kubesphere.GetDeployInfo(app.Resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	dd := resource.GetDeployInfo()

	if dd.Replicas == replicas {
		c.JSON(http.StatusOK, common.DefaultFail("当前实例数未变更，请检查！"))
		return
	}
	now := time.Now()
	apply := deploydao.DeployApply{
		AppName:          appName,
		FromImageVersion: app.GetFullImage(),
		ImageVersion:     app.GetFullImage(),
		Replicas:         replicas,
		FromReplicas:     dd.Replicas,
		ApplyId:          userId,
		Description:      "系统扩缩容",
		Status:           common.Close,
		OperatorId:       userId,
		GmtCreate:        &now,
		GmtModified:      &now,
		Resources:        app.Resources,
	}

	_, err = deploydao.SaveDeployApply(&apply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	resource, err = deployservice.DeployApp(app.Resources, appName, "", replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	log.Info(fmt.Sprintf("userId:%s execute scale app:%s at time:%s", userId, appName, time.Now().Format(common.DefaultTimeFormat)))
	c.JSON(http.StatusOK, common.SuccessData(*resource))
}

// 回滚
func Rollback(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := deploy.DeployForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
		return
	}

	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	appName := deployForm.AppName
	imageVersion := deployForm.ImageVersion
	app, _ := appdao.GetAppByName(appName)
	if app == nil {
		c.JSON(http.StatusOK, common.DefaultFail("App:"+appName+"不存在，请检查"))
		return
	}
	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有回滚["+appName+"]的权限"))
		return
	}

	appPath := app.GetShortImage()
	currentVersion := app.ImgVersion.String
	appInfo := tagservice.FetchAppInfo(appPath)
	tagsMap := make(map[string]tagdao.AppTag)
	if appInfo != nil && len(appInfo.Tags) > 0 {
		tags := appInfo.Tags
		for i, e := range tags {
			name := e.Name
			_, exists := tagsMap[name]
			if exists {
				continue
			}
			tagsMap[name] = tags[i]
		}
	}

	if splitSign := strings.Index(imageVersion, ":"); splitSign == -1 {
		c.JSON(http.StatusOK, common.DefaultFail("版本信息格式不符合要求，请检查！"))
		return
	}

	chooseVersion := strings.Split(imageVersion, ":")[1]
	chooseTag, exists := tagsMap[chooseVersion]
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("当前版本["+imageVersion+"]不存在，请检查！"))
		return
	}
	currentTag, exists := tagsMap[currentVersion]

	o := chooseTag.PushTime
	p := currentTag.PushTime
	// 选择的版本比当前晚
	if o.Sub(*p) > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("无法现在更新版本回滚！"))
		return
	}

	var replicas int64 = -1
	replicasInput := deployForm.Replicas
	if replicasInput != "" && common.IsNum(replicasInput) {
		repNum, _ := strconv.ParseInt(replicasInput, 0, 64)
		if repNum >= 0 {
			replicas = repNum
		}
	}

	callback := func(num int) {
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			healthservice.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err := deployservice.DeployApp(app.Resources, appName, deployForm.ImageVersion, replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	now := time.Now()
	apply := deploydao.DeployApply{
		AppName:          appName,
		FromImageVersion: app.GetFullImage(),
		ImageVersion:     imageVersion,
		Replicas:         -1,
		FromReplicas:     resource.GetDeployInfo().Replicas,
		ApplyId:          userId,
		Description:      deployForm.Description,
		Status:           common.Close,
		OperatorId:       userId,
		GmtCreate:        &now,
		GmtModified:      &now,
		Resources:        app.Resources,
	}

	_, err = deploydao.SaveDeployApply(&apply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	log.Info(fmt.Sprintf("userId:%s rollup app:%s at time:%s", userId, appName, time.Now().Format(common.DefaultTimeFormat)))
	c.JSON(http.StatusOK, common.SuccessData(*resource))
}

func Exec(c *gin.Context) {
	appName := c.Param("appName")
	podName := c.Param("podName")
	containerName := c.Param("containerName")

	if strings.Index(podName, appName) == -1 {
		c.JSON(http.StatusOK, common.DefaultFail("pod名称跟应用名称不匹配，请检查"))
		return
	}
	log := logger.GetInstance()
	permission := false
	roleName := c.GetString(common.ContextRoleName)
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		app, err := appdao.GetAppByName(appName)
		if err != nil {
			log.Error("get app by name cause error:" + err.Error())
			permission = false
		}

		if app == nil {
			permission = false
		} else {
			serviceLineId := app.ServiceLineId
			userId := c.GetUint(common.ContextUserId)
			permission, err = userlinedao.Exist(userId, serviceLineId)
			if err != nil {
				c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
				return
			}
		}
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("你无权限打开容器，请检查"))
		return
	}

	var upGrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		Subprotocols: []string{c.Request.Header.Get("Sec-WebSocket-Protocol")},
	}

	conn, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error("upgrade cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	defer conn.Close()
	targetConn, _, err := kubesphere.ExecContainerShell(podName, containerName)
	if err != nil {
		log.Error("conn target websocket " + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	defer targetConn.Close()
	go readMsg(conn, targetConn)
	writeMsg(conn, targetConn)
}

func writeMsg(conn *websocket.Conn, targetConn *websocket.Conn) {
	log := logger.GetInstance()
	for {
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			log.Error("web read cause error:" + err.Error())
			break
		}

		if messageType != websocket.TextMessage {
			continue
		}

		//log.Info("read content" + string(p))
		err = targetConn.WriteMessage(messageType, p)
		if err != nil {
			log.Error("write1 message target cause error:" + err.Error())
			break
		}
	}
}

func readMsg(conn *websocket.Conn, targetConn *websocket.Conn) {
	defer conn.Close()
	defer targetConn.Close()
	log := logger.GetInstance()
	for {
		msgType, pt, err := targetConn.ReadMessage()
		if err != nil {
			log.Error("read mesage target cause error:" + err.Error())
			break
		}

		//log.Info("read from kubesphere data:" + string(pt))
		err = conn.WriteMessage(msgType, pt)
		if err != nil {
			log.Info("write cause error:" + err.Error())
			break
		}
	}
}

func DeletePod(c *gin.Context) {
	appName := c.Param("appName")
	podName := c.Param("podName")
	if podName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入podName！"))
		return
	}

	if strings.Index(podName, appName) == -1 {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称与pod名称不匹配，请检查！"))
		return
	}

	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有删除应用["+appName+"]的权限"))
		return
	}

	_, err := kubesphere.DeletePod(podName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func GetAppTags(c *gin.Context) {
	appName, ok := c.GetQuery("appName")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称"))
		return
	}
	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称不能为空!"))
		return
	}

	app, _ := appdao.GetAppByName(appName)
	if app == nil {
		c.JSON(http.StatusOK, common.DefaultFail("应用不存在，请检查!"))
		return
	}

	resourceInfo, err := kubesphere.GetDeployInfo(app.Resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	deployInfo := resourceInfo.GetDeployInfo()
	if deployInfo == nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取发布信息出错了。"))
		return
	}
	imgVersion := deployInfo.GetImgVersion()
	appInfo := tagservice.FetchAppInfo(app.GetShortImage())
	if appInfo == nil {
		c.JSON(http.StatusOK, common.DefaultFail("应用版本获取出错了"))
		return
	}

	tags := appInfo.Tags
	if len(tags) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("应用版本信息为空，请检查"))
		return
	}

	sort.SliceStable(tags, func(i, j int) bool {
		return tags[i].PushTime.Sub(*tags[j].PushTime) > 0
	})

	newTags := make([]tagdao.AppTag, 0)
	k := -1
	for i, e := range tags {
		if e.Name == imgVersion {
			k = i
		}

		if k != -1 && i > k {
			newTags = append(newTags, tags[i])
		}

		if len(newTags) >= 5 {
			break
		}
	}

	appInfo.Tags = newTags
	c.JSON(http.StatusOK, common.SuccessData(appInfo))
}

//获取发布yml
func GetYmlInfo(c *gin.Context) {
	appName, exist := c.GetQuery("appName")
	if !exist {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用名称！"))
		return
	}
	if appName == "" || strings.Trim(appName, " ") == "" {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称不能为空"))
		return
	}

	resources, exist := c.GetQuery("resources")
	if !exist {
		c.JSON(http.StatusOK, common.DefaultFail("请输入发布类型！"))
		return
	}

	resourceInfo, err := kubesphere.GetDeployInfo(resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	metadata := resourceInfo.Metadata
	ymlMetaData := kubesphere.YmlResourceMeta{
		Name:        metadata.Name,
		Namespace:   metadata.Namespace,
		Labels:      metadata.Labels,
		Annotations: metadata.Annotations,
	}

	ymlResource := kubesphere.YmlResourceInfo{
		Kind:       resourceInfo.Kind,
		Metadata:   ymlMetaData,
		Spec:       resourceInfo.Spec,
		ApiVersion: resourceInfo.ApiVersion,
	}

	ymlContent, err := yaml.Marshal(ymlResource)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(string(ymlContent)))
}

func YmlDeploy(c *gin.Context) {
	log := logger.GetInstance()
	content, exists := c.GetPostForm("ymlContent")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入yml内容！"))
		return
	}

	appName, exists := c.GetPostForm("appName")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用名称！"))
		return
	}

	jsonStr, err := y2j.YAMLToJSON([]byte(content))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	submitResourceInfo := kubesphere.ResourceInfo{}
	err = json.Unmarshal(jsonStr, &submitResourceInfo)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	app, _ := appdao.GetAppByName(appName)
	if app == nil {
		c.JSON(http.StatusOK, common.DefaultFail("App:"+appName+"不存在，请检查"))
		return
	}
	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appdao.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有修改["+appName+"]的权限"))
		return
	}

	currentResourceInfo, err := kubesphere.GetDeployInfo(app.Resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取当前应用["+appName+"]出错："+err.Error()))
		log.Info("获取当前应用[" + appName + "]出错" + err.Error())
		return
	}

	if currentResourceInfo == nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取当前应用["+appName+"]信息为空"))
		log.Info("获取当前应用[" + appName + "]出错" + err.Error())
		return
	}

	san := submitResourceInfo.Metadata.Name
	can := currentResourceInfo.Metadata.Name
	if san != can {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称不能被修改！"))
		return
	}
	si := submitResourceInfo.GetDeployInfo()
	ci := currentResourceInfo.GetDeployInfo()
	if si.Replicas != ci.Replicas {
		c.JSON(http.StatusOK, common.DefaultFail("应用副本不能被修改！"))
		return
	}

	if si.ImageVersion != ci.ImageVersion {
		c.JSON(http.StatusOK, common.DefaultFail("应用镜像不能被修改！"))
		return
	}

	r, err := kubesphere.Deploy(app.Resources, appName, string(jsonStr))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(r))
}
