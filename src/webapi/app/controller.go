package app

import (
	"database/sql"
	"devops/src/common"
	"devops/src/dao/alarmconfigdao"
	"devops/src/dao/appdao"
	"devops/src/dao/appfiledao"
	"devops/src/dao/applydeploynodedao"
	"devops/src/dao/containerdao"
	"devops/src/dao/healthstatusdao"
	"devops/src/dao/nodedao"
	"devops/src/dao/tagdao"
	"devops/src/dao/userlinedao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/appfileservice"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice"
	"devops/src/service/healthservice"
	"devops/src/service/tagservice"
	"devops/src/webapi/form"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	log               = logger.GetInstance()
	appHostCounterMap = sync.Map{}
	appHostMap        = sync.Map{}
)

func SearchApp(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search form.SearchForm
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

	var lineIds []uint
	if search.ServiceLineId != 0 {
		lineIds = []uint{search.ServiceLineId}
	}

	paginate, err := appservice.SearchApps(search.Name, lineIds, pageNo, pageSize)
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

	var appVO appservice.AppVO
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
	} else {
		nullServiceName.Valid = false
		nullServiceName.String = ""
	}

	app := appdao.App{
		Id:            appVO.Id,
		GmtModified:   &now,
		ServiceName:   nullServiceName,
		ServiceLineId: appVO.ServiceLineId,
		GmtCreate:     nil,
	}

	success, err := appdao.ModifyApp(&app, "gmt_modified", "service_name", "service_line_id")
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

	var appVO appservice.AppVO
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

	dbApp, _ := appdao.GetAppByName(appName)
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

	app := appdao.App{
		AppName:       appVO.AppName,
		ServiceName:   nullServiceName,
		ServiceLineId: appVO.ServiceLineId,
		GmtModified:   &now,
		GmtCreate:     &now,
	}

	id, err := appdao.AddApp(&app)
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
	var memory int = 0
	if templateVO.Memory != nil {
		memory = *templateVO.Memory
		if memory != 0 && memory < 4 {
			c.JSON(http.StatusOK, common.DefaultFail("容器内存不能小于4MB，请重新输入！"))
			return
		}
	}

	var cpus float32 = 0.0
	if templateVO.Cpus != nil {
		cpus = *templateVO.Cpus
	}

	appId := templateVO.AppId
	at, err := appdao.GetAppTemplate(appId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	isAdd := false
	if at == nil || *at == (appdao.AppTemplate{}) {
		isAdd = true
	}

	configService := common.GetWebConfigInstance()
	imagePath := fmt.Sprintf("%s/%s", configService.GetHarborAddress(), templateVO.Image)
	now := time.Now()
	if isAdd {
		at = &appdao.AppTemplate{
			AppId:           templateVO.AppId,
			AppName:         templateVO.AppName,
			Image:           templateVO.Image,
			HealthCheckUrl:  templateVO.HealthCheckUrl,
			HealthCheckType: *templateVO.HealthCheckType,
			HealthCheckPath: templateVO.HealthCheckPath,
			Envs:            templateVO.GetEnvs(),
			Ports:           templateVO.GetPorts(),
			Mounts:          templateVO.GetMount(),
			NetworkMode:     templateVO.NetworkMode,
			Health:          templateVO.GetHealthConfig(),
			CloseWait:       *templateVO.StopWait,
			HasSeq:          hasSeq,
			RestartPolicy:   templateVO.RestartPolicy,
			Cpus:            cpus,
			Memory:          memory,
			GmtModified:     &now,
			GmtCreate:       &now,
			Privileged:      templateVO.Privileged,
			User:            templateVO.User,
			CmdArgs:         templateVO.CmdArgs,
			CmdEnabled:      templateVO.CmdEnabled,
			CmdText:         templateVO.CmdText,
		}

		_, err = appdao.AddAppTemplate(at)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
	} else {
		at = &appdao.AppTemplate{
			Id:              at.Id,
			AppId:           templateVO.AppId,
			AppName:         templateVO.AppName,
			Image:           templateVO.Image,
			HealthCheckUrl:  templateVO.HealthCheckUrl,
			HealthCheckType: *templateVO.HealthCheckType,
			HealthCheckPath: templateVO.HealthCheckPath,
			Envs:            templateVO.GetEnvs(),
			Ports:           templateVO.GetPorts(),
			Mounts:          templateVO.GetMount(),
			NetworkMode:     templateVO.NetworkMode,
			Health:          templateVO.GetHealthConfig(),
			CloseWait:       *templateVO.StopWait,
			RestartPolicy:   templateVO.RestartPolicy,
			Cpus:            cpus,
			Memory:          memory,
			HasSeq:          hasSeq,
			GmtModified:     &now,
			Privileged:      templateVO.Privileged,
			User:            templateVO.User,
			CmdEnabled:      templateVO.CmdEnabled,
			CmdArgs:         templateVO.CmdArgs,
			CmdText:         templateVO.CmdText,
		}

		_, err = appdao.EditAppTemplate(at,
			"image",
			"envs",
			"ports",
			"mounts",
			"network_mode",
			"health",
			"close_wait",
			"restart_policy",
			"health_check_url",
			"health_check_path",
			"health_check_type",
			"has_seq",
			"cpus",
			"memory",
			"gmt_modified",
			"privileged",
			"user",
			"cmd_enabled",
			"cmd_args",
			"cmd_text",
		)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
	}

	app := &appdao.App{
		Id:        appId,
		ImagePath: imagePath,
	}
	success, err := appdao.ModifyApp(app)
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
		result := dockerservice.HasSeq(e)
		if result {
			return result
		}
	}

	return false
}

func UserSearchApp(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search form.SearchForm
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

	userId := c.GetUint(common.ContextUserId)
	roleName := c.GetString(common.ContextRoleName)

	// 管理员，显示全部
	var serviceLineIds []uint
	if roleName == common.DefaultAdmin {
		serviceLineIds = make([]uint, 0)
	} else {
		lineIds, err := userlinedao.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		if len(lineIds) <= 0 {
			serviceLineIds = []uint{0}
		} else {
			serviceLineIds = lineIds
		}
	}

	paginate, err := appservice.SearchApps(search.Name, serviceLineIds, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func AppRestart(c *gin.Context) {
	appName, exists := c.GetQuery("appName")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入appName"))
		return
	}

	app, err := appservice.GetAppByName(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	appTemplate, err := appservice.GetAppTemplateVO(app.Id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	containers, err := dockerservice.SearchContainers(nil, appName, false)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(containers) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("无容器,请检查！"))
		return
	}

	go func() {
		for _, item := range containers {
			node, err := nodedao.FetchNode(item.NodeId)
			if err != nil {
				log.Error(fmt.Sprintf("fetch node[%d] cause error:%v", item.NodeId, err))
				return
			}

			now := time.Now()
			updateObj := containerdao.Container{
				Id:               item.Id,
				TargetStatus:     9,
				TargetStatusTime: &now,
			}

			_, err = containerdao.UpdateContainer(updateObj)
			if err != nil {
				log.Error(fmt.Sprintf("update container[%s] for node[%s] cause error:%v", item.ContainerName, node.Ip, err))
				return
			}
			_, err = dockerservice.SyncRestart(node, item.ContainerId, item.ContainerName, true)
			if err != nil {
				log.Error(fmt.Sprintf("restart container[%s] for node[%s] cause error:%v", item.ContainerName, node.Ip, err))
				return
			}

			updateObj = containerdao.Container{
				Id:               item.Id,
				TargetStatus:     0,
				TargetStatusTime: nil,
				Status:           3,
				GmtModified:      &now,
			}
			_, err = containerdao.UpdateContainer(updateObj, "target_status", "target_status_time", "status", "gmt_modified")
			if err != nil {
				log.Error(fmt.Sprintf("update container info cause error:%v", err))
			}

			url := appTemplate.GetHealthUrl(node.Ip)
			for {
				healthChecker := healthservice.CreateHealthChecker(uint(*appTemplate.HealthCheckType), url)
				result, _ := healthChecker.Check()
				t := time.Now()

				// 健康检查成功或者超过6分钟
				if result || t.Sub(now) > common.DefaultCheckTimeout*time.Minute {
					break
				}

				time.Sleep(5 * time.Second)
			}
		}
	}()

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func GetAppHosts(c *gin.Context) {
	appName, ok := c.GetQuery("appName")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称"))
		return
	}

	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("应用名称不能为空!"))
		return
	}

	var rr = &AppHostInfos{}
	ahi, _ := appHostMap.LoadOrStore(appName, rr)
	appHostInfo := ahi.(*AppHostInfos)
	// 缓存1秒
	interval := time.Second.Milliseconds()
	if appHostInfo.LastVisitTime > 0 && (time.Now().UnixMilli() < appHostInfo.LastVisitTime+interval) {
		c.JSON(http.StatusOK, common.SuccessData(appHostInfo))
		return
	}

	var appNames []string
	appNames = append(appNames, appName)
	apps, err := appdao.GetAppsByNames(appNames)
	if err != nil {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(apps) <= 0 {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail("应用不存在，请检查!"))
		return
	}

	app := apps[0]
	id := app.Id

	appCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Namespace: "devops",
			Name:      "app_host_counter",
			ConstLabels: map[string]string{
				"appName": appName,
			},
		})
	counter, loaded := appHostCounterMap.LoadOrStore(appName, appCounter)
	prometheusCounter := counter.(prometheus.Counter)
	if !loaded {
		prometheus.MustRegister(prometheusCounter)
	}
	prometheusCounter.Inc()

	appTemplate, err := appdao.GetAppTemplate(id)
	if err != nil {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	portStr := appTemplate.HealthCheckUrl
	port, err := strconv.Atoi(portStr)
	if err != nil {
		port = 80
	}

	containers, err := containerdao.FetchContainersByCondition(appNames, nil)
	if err != nil {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	if len(containers) <= 0 {
		appHostInfo.LastVisitTime = time.Now().UnixMilli()
		c.JSON(http.StatusOK, common.DefaultFail("无容器，请检查！"))
		return
	}

	var nodeIds []uint
	for _, item := range containers {
		nodeIds = append(nodeIds, item.NodeId)
	}
	nodes, err := nodedao.FetchNodesByIds(nodeIds)
	if err != nil {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	var hosts []*HostInfo
	nodeMap := make(map[string]*HostInfo)
	for _, item := range nodes {
		host := HostInfo{
			Ip:      item.Ip,
			Port:    port,
			Weight:  1,
			Healthy: true,
		}
		hosts = append(hosts, &host)
		nodeMap[host.ToString()] = &host
	}

	appHostInfo.Hosts = hosts

	// 1小时内发布失败的
	var statusList []applydeploynodedao.ApplyDeployStatus
	statusList = append(statusList, applydeploynodedao.ApplyDeployStatusRunning)
	now := time.Now()
	startTime := now.Add(-1 * time.Hour * 1)
	endTime := now.Add(1 * time.Hour)
	deployNodes, err := applydeploynodedao.SearchByAppNameAndTime(appName, statusList, &startTime, &endTime, "node_ip")
	if err != nil {
		appHostMap.Delete(appName)
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(deployNodes) != 0 {
		for _, deployNode := range deployNodes {
			ni := deployNode.NodeIp
			np := appTemplate.HealthCheckUrl
			inst := fmt.Sprintf("%s:%s", ni, np)
			obj, ok := nodeMap[inst]
			if ok {
				obj.Healthy = false
			}
		}
	}

	// 如果健康检查关闭，直接返回
	alarms, err := alarmconfigdao.SearchByAppNames(appNames)
	if err != nil {
		appHostInfo.LastVisitTime = time.Now().UnixMilli()
		c.JSON(http.StatusOK, common.SuccessData(appHostInfo))
		return
	}

	if len(alarms) <= 0 || !alarms[0].Enable {
		appHostInfo.LastVisitTime = time.Now().UnixMilli()
		c.JSON(http.StatusOK, common.SuccessData(appHostInfo))
		return
	}

	healthStatus, err := healthstatusdao.SearchByAppNames(appNames)
	if err != nil {
		appHostInfo.LastVisitTime = time.Now().UnixMilli()
		c.JSON(http.StatusOK, common.SuccessData(appHostInfo))
		return
	}

	for _, item := range healthStatus {
		i := item.Instance
		s := item.HealthStatus
		if nodeMap[i] != nil {
			ns := nodeMap[i].Healthy
			nodeMap[i].Healthy = ns && s
		}
	}
	appHostInfo.LastVisitTime = time.Now().UnixMilli()
	c.JSON(http.StatusOK, common.SuccessData(appHostInfo))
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

	imgVersion := app.ImgVersion.String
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
		ti := tags[i].PushTime
		tj := tags[j].PushTime

		// nil 值排在最后（降序时）
		if ti == nil && tj == nil {
			return false
		}
		if ti == nil {
			return false // i 是 nil，排在后面
		}
		if tj == nil {
			return true // j 是 nil，i 排在前面
		}

		// 降序：时间越大的越靠前
		return ti.Sub(*tj) > 0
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

		if len(newTags) >= 10 {
			break
		}
	}

	appInfo.Tags = newTags
	c.JSON(http.StatusOK, common.SuccessData(appInfo))
}

func FetchAppContainers(c *gin.Context) {
	appName := strings.Trim(c.Query("appName"), " ")
	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用名称"))
		return
	}
	go func() {
		dockerservice.SyncAppContainers(appName)
	}()
	containers, err := dockerservice.SearchContainers(nil, appName, false)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(containers))
}

func AddAppFile(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var form AppFileForm
	err = json.Unmarshal(rawData, &form)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	appId := form.AppId
	if appId == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用"))
		return
	}

	configId := form.ConfigId
	if configId == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择配置"))
		return
	}

	mapperFilePath := form.MapperFilePath
	if strings.Trim(mapperFilePath, " ") == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入映射文件路径"))
		return
	}

	if !strings.HasPrefix(mapperFilePath, "/") {
		c.JSON(http.StatusOK, common.DefaultFail("映射文件路径必须以/开头"))
		return
	}

	if strings.HasSuffix(mapperFilePath, "/") {
		c.JSON(http.StatusOK, common.DefaultFail("映射文件路径不能以/结尾"))
		return
	}
	appFile, err := appfileservice.LoadByAppConfigId(appId, mapperFilePath)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if appFile != nil {
		c.JSON(http.StatusOK, common.DefaultFail("映射关系已存在"))
		return
	}

	appFile = &appfiledao.AppFile{
		AppId:          appId,
		ConfigId:       configId,
		MapperFilePath: mapperFilePath,
	}

	_, err = appfileservice.Add(appFile)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	appConfigs, err := appfileservice.GetAppFileInfoByAppId(appId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(appConfigs) <= 0 {
		appConfigs = make([]appfileservice.AppFileConfig, 0)
	}
	c.JSON(http.StatusOK, common.SuccessData(appConfigs))
}

func DeleteAppFile(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	if id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入正确的id"))
		return
	}
	appFile, err := appfileservice.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	appId := appFile.AppId
	appfileservice.Delete([]uint64{id})
	appConfigs, err := appfileservice.GetAppFileInfoByAppId(appId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(appConfigs) <= 0 {
		appConfigs = make([]appfileservice.AppFileConfig, 0)
	}
	c.JSON(http.StatusOK, common.SuccessData(appConfigs))
}

func AuthInfo(c *gin.Context) {
	skip, ok := c.GetQuery("skip")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入skip"))
		return
	}
	s, e := strconv.ParseBool(skip)
	if e != nil {
		c.JSON(http.StatusOK, common.DefaultFail("skip错误:"+e.Error()))
		return
	}
	common.GetWebConfigInstance().SetSkipAuth(s)
	c.JSON(http.StatusOK, common.SuccessData(true))
}
