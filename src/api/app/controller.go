package app

import (
	"database/sql"
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/appservice"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	log = logger.GetInstance()
)

func SearchApp(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search model.SearchForm
	err = json.Unmarshal(rawData, &search)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	pageNo := search.PageNum
	if pageNo <= 0 {
		pageNo = 1
	}

	pageSize := search.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	paginate, err := appservice.SearchApps(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func Modify(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var appVO model.AppVO
	err = json.Unmarshal(rawData, &appVO)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := appVO.Id
	if id <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用ID"))
		return
	}

	serviceLineId := appVO.ServiceLineId
	if serviceLineId <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	now := time.Now()
	serviceName := appVO.ServiceName
	var nullServiceName sql.NullString
	if serviceName != "" {
		nullServiceName.Valid = true
		nullServiceName.String = serviceName
	}

	app := appservice.App{
		Id:            appVO.Id,
		GmtModified:   &now,
		ServiceName:   nullServiceName,
		ServiceLineId: appVO.ServiceLineId,
		GmtCreate:     nil,
	}

	success, err := appservice.ModifyApp(&app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func Add(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var appVO model.AppVO
	err = json.Unmarshal(rawData, &appVO)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	appName := strings.Trim(appVO.AppName, " ")
	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用名"))
		return
	}

	dbApp, _ := appservice.GetAppByName(appName)
	if dbApp != nil {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("应用[%s]已经存在", appName)))
		return
	}

	serviceLineId := appVO.ServiceLineId
	if serviceLineId <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	now := time.Now()
	serviceName := appVO.ServiceName
	var nullServiceName sql.NullString
	if serviceName != "" {
		nullServiceName.Valid = true
		nullServiceName.String = serviceName
	}

	app := appservice.App{
		AppName:       appVO.AppName,
		ServiceName:   nullServiceName,
		ServiceLineId: appVO.ServiceLineId,
		GmtModified:   &now,
		GmtCreate:     &now,
	}

	id, err := appservice.AddApp(&app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(id))
}

func Delete(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	success, err := appservice.DelApp(id)
	if err != nil {
		log.Error("delete app cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail("删除应用出错！"))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func AppTemplateGet(c *gin.Context) {
	log := logger.GetInstance()
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}
	template, err := appservice.GetAppTemplateVO(uint(id))
	if err != nil {
		log.Error(fmt.Sprintf("fetch template info cause error:%v", err))
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*template))
}

func EditAppTemplate(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var templateVO appservice.AppTemplateVO
	err = json.Unmarshal(rawData, &templateVO)
	if err != nil {
		log.Error(fmt.Sprintf("add template convert template info cause error:%v", err))
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}
	// 输入校验，并提示
	if valid := service.Validate(templateVO, errorCallback); !valid {
		return
	}

	// 健康检查校验
	if templateVO.HealthEnable {
		healthConfig := templateVO.HealthConfig
		if healthConfig == nil {
			c.JSON(http.StatusOK, common.DefaultFail("请设置健康检查"))
			return
		}

		test := templateVO.HealthConfig.Test
		if test == "" {
			c.JSON(http.StatusOK, common.DefaultFail("请设置健康检查命令"))
			return
		}
	}

	// 端口映射检查
	if templateVO.NetworkMode == "default" {
		ports := templateVO.Ports
		if ports != nil && len(ports) > 0 {
			m := make(map[string]byte, 0)
			for _, item := range ports {
				privatePort := item.PrivatePort
				publicPort := item.PublicPort
				if !common.IsNum(publicPort) {
					c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("对外端口[%s]不是有效的数字", publicPort)))
					return
				}

				if !common.IsNum(privatePort) {
					c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("内部端口[%s]不是有效的数字", privatePort)))
					return
				}
				_, exist := m[publicPort]
				if exist {
					c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("端口映射[%s]重复设置，请检查", item.PublicPort)))
					return
				}

				m[item.PublicPort] = 0x1
			}
		}
	}

	envs := templateVO.Envs
	hasSeq := false
	if envs != nil && len(envs) > 0 {
		var strList []string
		for k, v := range envs {
			strList = append(strList, k)
			strList = append(strList, v)
		}

		hasSeq = FindSeq(strList)
	}

	// 挂载检查
	mounts := templateVO.Mounts
	if mounts != nil && len(mounts) > 0 {
		m := make(map[string]byte, 0)
		for _, item := range mounts {
			_, exists := m[item.Destination]
			if exists {
				c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("挂载映射[%d]重复设置，请检查", item.Destination)))
				return
			}

			m[item.Destination] = 0x1
		}
	}

	appId := templateVO.AppId
	at, err := appservice.GetAppTemplate(appId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	isAdd := false
	if at == nil || *at == (appservice.AppTemplate{}) {
		isAdd = true
	}

	configService := model.GetWebConfigInstance()
	imagePath := configService.GetHarborAddress() + "/" + templateVO.Image
	now := time.Now()
	if isAdd {
		at = &appservice.AppTemplate{
			AppId:         templateVO.AppId,
			AppName:       templateVO.AppName,
			Image:         templateVO.Image,
			Envs:          templateVO.GetEnvs(),
			Ports:         templateVO.GetPorts(),
			Mounts:        templateVO.GetMount(),
			NetworkMode:   templateVO.NetworkMode,
			Health:        templateVO.GetHealthConfig(),
			CloseWait:     *templateVO.StopWait,
			HasSeq:        hasSeq,
			RestartPolicy: templateVO.RestartPolicy,
			GmtModified:   &now,
			GmtCreate:     &now,
		}

		_, err = appservice.AddAppTemplate(at)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
	} else {
		at = &appservice.AppTemplate{
			Id:            at.Id,
			AppId:         templateVO.AppId,
			AppName:       templateVO.AppName,
			Image:         templateVO.Image,
			Envs:          templateVO.GetEnvs(),
			Ports:         templateVO.GetPorts(),
			Mounts:        templateVO.GetMount(),
			NetworkMode:   templateVO.NetworkMode,
			Health:        templateVO.GetHealthConfig(),
			CloseWait:     *templateVO.StopWait,
			RestartPolicy: templateVO.RestartPolicy,
			HasSeq:        hasSeq,
			GmtModified:   &now,
		}

		_, err = appservice.EditAppTemplate(at,
			"image",
			"envs",
			"ports",
			"mounts",
			"network_mode",
			"health",
			"close_wait",
			"restart_policy",
			"has_seq",
			"gmt_modified")
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
	}

	app := &appservice.App{
		Id:        appId,
		ImagePath: imagePath,
	}
	success, err := appservice.ModifyApp(app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func AppHasSeq(c *gin.Context) {
	val, ok := c.GetQuery("appId")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var appId uint64 = 0
	if common.IsNum(val) {
		appId, _ = strconv.ParseUint(val, 0, 64)
	}
	has, err := appservice.HasSeq(uint(appId))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(has))
}

// 获取seq变量
func FindSeq(strList []string) bool {
	for _, e := range strList {
		matches := common.FindArgs(e, "\\${.*?}")
		if matches != nil && len(matches) > 0 {
			for _, m := range matches {
				if m == "seq" {
					return true
				}
			}
		}
	}

	return false
}
