package kubephere

import (
	"devops/src/common"
	"devops/src/health"
	"devops/src/kubesphere"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/userlineservice"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net/http"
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
		serviceLineIds, err := userlineservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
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
	app, err := appservice.GetAppByName(appName)
	var permission = false
	if err != nil {
		log.Info("get app by name cause error:" + err.Error())
	}

	roleName := c.GetString(common.ContextRoleName)
	if roleName == common.DefaultAdmin {
		permission = true
	} else {
		if app == nil {
			permission = false
		} else {
			serviceLineId := app.ServiceLineId
			userId := c.GetUint(common.ContextUserId)
			permission, err = userlineservice.Exist(userId, serviceLineId)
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
		serviceLineIds, err := userlineservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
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

	resource, err := kubesphere.Restart(resources, appName)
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

	deployForm := model.ScaleAppForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
		return
	}

	service.Validate(deployForm, errorCallback)
	appName := deployForm.AppName
	app, _ := appservice.GetAppByName(appName)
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
		serviceLineIds, err := userlineservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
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
	}

	callback := func(num int) {
		app, err := appservice.GetAppByName(appName)
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			health.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err := kubesphere.DeployApp(app.Resources, appName, "", replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	log.Info(fmt.Sprintf("userId:%s execute scale app:%s at time:%s", userId, appName, time.Now().Format(common.DefaultTimeFormat)))
	c.JSON(http.StatusOK, common.SuccessData(*resource))
}

func DeployApp(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := model.DeployForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
		return
	}

	service.Validate(deployForm, errorCallback)
	appName := deployForm.AppName
	app, _ := appservice.GetAppByName(appName)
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
		serviceLineIds, err := userlineservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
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
	}

	callback := func(num int) {
		app, err := appservice.GetAppByName(appName)
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			health.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err := kubesphere.DeployApp(app.Resources, appName, deployForm.ImageVersion, replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	log.Info(fmt.Sprintf("userId:%s execute scale app:%s at time:%s", userId, appName, time.Now().Format(common.DefaultTimeFormat)))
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
		app, err := appservice.GetAppByName(appName)
		if err != nil {
			log.Error("get app by name cause error:" + err.Error())
			permission = false
		}

		if app == nil {
			permission = false
		} else {
			serviceLineId := app.ServiceLineId
			userId := c.GetUint(common.ContextUserId)
			permission, err = userlineservice.Exist(userId, serviceLineId)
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
		serviceLineIds, err := userlineservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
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
