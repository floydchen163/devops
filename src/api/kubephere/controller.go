package kubephere

import (
	"devops/src/common"
	"devops/src/health"
	"devops/src/kubesphere"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service/appservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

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
	c.JSON(http.StatusOK, common.SuccessData(*resources))
}

func GetK8sPods(c *gin.Context) {
	appName := c.Query("appName")
	sortBy := c.Query("sortBy")
	resources, err := kubesphere.GetPodInfos(appName, sortBy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(*resources))
}

//重启应用
func RestartDeploy(c *gin.Context) {
	appName := c.Query("appName")
	resource, err := kubesphere.Restart(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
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

	var replicas int64 = -1
	replicasInput := deployForm.Replicas
	if replicasInput != "" && common.IsNum(replicasInput) {
		repNum, _ := strconv.ParseInt(replicasInput, 0, 64)
		if repNum >= 0 {
			replicas = repNum
		}
	}

	appName := deployForm.AppName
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

	resource, err := kubesphere.DeployApp(appName, deployForm.ImageVersion, replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(*resource))
}
