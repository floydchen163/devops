package appservice

import (
	"database/sql"
	"devops/src/common"
	"devops/src/dao/alarmconfigdao"
	"devops/src/dao/appdao"
	"devops/src/dao/containerdao"
	"devops/src/dao/deploylogdao"
	"devops/src/dao/healthstatusdao"
	"devops/src/dao/linedao"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"devops/src/service/appfileservice"
	"devops/src/service/configservice"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	log = logger.GetInstance()
)

func SearchApps(appName string, lineIds []uint, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := appdao.SearchApps(appName, lineIds, pageNo, pageSize)
	if err != nil {
		return nil, err
	}

	ap := paginate.List
	appList := ap.([]appdao.App)
	if len(appList) <= 0 {
		paginate.SetList([]AppVO{})
		return paginate, nil
	}

	serviceLineIds := make([]uint, 0)
	var appNames []string
	for _, app := range appList {
		if app.ServiceLineId > 0 {
			serviceLineIds = append(serviceLineIds, app.ServiceLineId)
		}

		appNames = append(appNames, app.AppName)
	}

	var serviceLineMap map[uint]linedao.ServiceLine
	if len(serviceLineIds) > 0 {
		serviceLineMap, _ = linedao.LoadByIds(serviceLineIds)
	}

	containers, _ := containerdao.FetchContainersByCondition(appNames, nil)
	var nodeIdMap = make(map[uint]byte)
	var appNodeMap = make(map[string](*[]uint))
	var nodeContainerMap = make(map[uint](*containerdao.Container))
	for i, c := range containers {
		nodeContainerMap[c.NodeId] = &containers[i]
		nodeList, exists := appNodeMap[c.ContainerName]
		if !exists {
			a := make([]uint, 0)
			nodeList = &a
			appNodeMap[c.ContainerName] = &a
		}
		*nodeList = append(*nodeList, c.NodeId)
		_, exists = nodeIdMap[c.NodeId]
		if exists {
			continue
		}
		nodeIdMap[c.NodeId] = 0x1
	}

	var nodeIds []uint
	for k, _ := range nodeIdMap {
		nodeIds = append(nodeIds, k)
	}

	nodeMap, _ := nodedao.FetchNodeMapByIds(nodeIds)

	var appVOList []AppVO
	for _, app := range appList {
		n := app.AppName
		nn, ok := appNodeMap[n]
		var hosts []Host
		if ok {
			if len(*nn) > 0 {
				for _, e := range *nn {
					node, exits := nodeMap[e]
					c, ok := nodeContainerMap[e]
					if exits && ok {
						host := Host{
							Ip:     node.Ip,
							Status: c.Status,
						}
						hosts = append(hosts, host)
					}
				}
			}
		}

		vo := AppVO{
			Id:            app.Id,
			AppName:       app.AppName,
			ServiceName:   app.GetServiceName(),
			ServiceLineId: app.ServiceLineId,
			Hosts:         hosts,
			GmtCreate:     app.GmtCreate.Format(common.DefaultTimeFormat),
			GmtModified:   app.GmtModified.Format(common.DefaultTimeFormat),
		}
		serviceLineId := app.ServiceLineId
		line, exists := serviceLineMap[serviceLineId]
		if exists {
			vo.ServiceLineName = line.ServiceLineName
		}

		appVOList = append(appVOList, vo)
	}

	// 关联健康检查状态
	alarms, _ := alarmconfigdao.SearchByAppNames(appNames)
	alarmEnableMap := make(map[string]bool)
	for _, ac := range alarms {
		alarmEnableMap[ac.AppName] = ac.Enable
	}

	healthStatuses, _ := healthstatusdao.SearchByAppNames(appNames)
	healthStatusMap := make(map[string]bool)
	for _, hs := range healthStatuses {
		ip := strings.Split(hs.Instance, ":")[0]
		if existing, ok := healthStatusMap[ip]; ok {
			healthStatusMap[ip] = existing && hs.HealthStatus
		} else {
			healthStatusMap[ip] = hs.HealthStatus
		}
	}

	for i, vo := range appVOList {
		enable, hasAlarm := alarmEnableMap[vo.AppName]
		for j, host := range vo.Hosts {
			healthy := true
			if hasAlarm && enable {
				if hs, ok := healthStatusMap[host.Ip]; ok {
					healthy = hs
				}
			}
			appVOList[i].Hosts[j].Healthy = healthy
		}
	}

	paginate.SetList(appVOList)
	return paginate, nil
}

func GetAppTemplateVO(appId uint) (*AppTemplateVO, error) {
	app, err := appdao.GetAppById(appId)
	if err != nil {
		return nil, err
	}

	template, err := appdao.GetAppTemplate(appId)
	serviceName := ""
	if app.ServiceName.Valid {
		serviceName = app.ServiceName.String
	}
	var result AppTemplateVO
	if err != nil || *template == (appdao.AppTemplate{}) {
		result = AppTemplateVO{
			AppId:       appId,
			AppName:     app.AppName,
			ServiceName: serviceName,
			Privileged:  true,
		}

		appFileConfig, _ := appfileservice.GetAppFileInfoByAppId(uint64(appId))
		result.AppFileConfigList = appFileConfig

		configs, err := configservice.GetAllConfig()
		var configList = make([]appfileservice.AppFileConfig, 0)
		if err == nil && len(configs) > 0 {
			for _, c := range configs {
				configList = append(configList, appfileservice.AppFileConfig{
					ConfigId:   c.Id,
					ConfigName: c.ConfigName,
					ConfigDesc: c.ConfigDesc,
				})
			}
		}

		result.ConfigList = configList
		return &result, nil
	}

	mounts, err := template.GetMounts()
	if err != nil {
		log.Error(fmt.Sprintf("mount parser cause error:%v---for appId:%d", err, appId))
	}

	ports, err := template.GetPorts()
	if err != nil {
		log.Error(fmt.Sprintf("port parser cause error:%v---for appId:%d", err, appId))
	}

	healthConfigVO, err := template.GetHealthConfig()
	if err != nil {
		log.Error(fmt.Sprintf("healthConfigVO parser cause error:%v---for appId:%d", err, appId))
	}

	envs, err := template.GetEnvs()
	if err != nil {
		log.Error(fmt.Sprintf("env parser cause error:%v---for appId:%d", err, appId))
	}

	result = AppTemplateVO{
		Id:              template.Id,
		AppId:           template.AppId,
		AppName:         template.AppName,
		Image:           template.Image,
		ServiceName:     serviceName,
		Mounts:          mounts,
		Ports:           ports,
		HealthConfig:    healthConfigVO,
		HealthCheckPath: template.HealthCheckPath,
		HealthCheckType: &template.HealthCheckType,
		HealthEnable:    healthConfigVO != nil,
		NetworkMode:     template.NetworkMode,
		HealthCheckUrl:  template.HealthCheckUrl,
		StopWait:        &template.CloseWait,
		RestartPolicy:   template.RestartPolicy,
		Envs:            envs,
		Cpus:            &template.Cpus,
		Memory:          &template.Memory,
		GmtCreate:       template.GmtCreate.Format(common.DefaultTimeFormat),
		GmtModified:     template.GmtModified.Format(common.DefaultTimeFormat),
		Privileged:      template.Privileged,
		User:            template.User,
		CmdEnabled:      template.CmdEnabled,
		CmdArgs:         template.CmdArgs,
		CmdText:         template.CmdText,
	}

	appFileConfig, _ := appfileservice.GetAppFileInfoByAppId(uint64(appId))
	result.AppFileConfigList = appFileConfig

	configs, err := configservice.GetAllConfig()
	var configList = make([]appfileservice.AppFileConfig, 0)
	if err == nil && len(configs) > 0 {
		for _, c := range configs {
			configList = append(configList, appfileservice.AppFileConfig{
				ConfigId:   c.Id,
				ConfigName: c.ConfigName,
				ConfigDesc: c.ConfigDesc,
			})
		}
	}

	result.ConfigList = configList
	return &result, nil
}

func HasSeq(appId uint) (bool, error) {
	return appdao.HasSeq(appId)
}

func GetAppByName(appName string) (*appdao.App, error) {
	return appdao.GetAppByName(appName)
}

func GetAppById(id uint) (*appdao.App, error) {
	return appdao.GetAppById(id)
}

// 更新应用最新发布版本
func UpdateAppImageVersion(appName string, imageVersion string) (bool, error) {
	app, err := appdao.GetAppByName(appName)
	if err != nil {
		return false, err
	}

	iv := sql.NullString{
		Valid:  true,
		String: imageVersion,
	}
	now := time.Now()
	updateOjb := &appdao.App{
		Id:          app.Id,
		ImgVersion:  iv,
		GmtModified: &now,
	}

	return appdao.ModifyApp(updateOjb)
}

func GetAppNamesServiceLineIds(serviceLineIds []uint) ([]string, error) {
	return appdao.GetAppNamesServiceLineIds(serviceLineIds)
}

func GetAppInfosServiceLineIds(serviceLineIds []uint64) ([]appdao.App, error) {
	return appdao.GetAppInfosServiceLine(serviceLineIds)
}

func GetAppsByNames(appNames []string) ([]appdao.App, error) {
	return appdao.GetAppsByNames(appNames)
}

func DelApp(id uint64) (bool, error) {
	success, err := appdao.DelApp(id)
	if err != nil {
		return false, err
	}

	if !success {
		return success, err
	}

	success, err = appfileservice.DeleteByAppId(id)
	if err != nil {
		return false, err
	}

	if !success {
		return success, err
	}
	return appdao.DelAppTemplate(id)
}

func DoHealthCheck() *common.TimeTicker {
	timeTicker := common.NewTimeTicker(time.NewTicker(5*time.Minute), func() error {
		if !common.GetLocalConfigInstance().Health.Check {
			return nil
		}

		appCheckOperators, err := FetchAllCheckOperators()
		if err != nil {
			return err
		}

		size := len(appCheckOperators)
		if size > 0 {
			var wg sync.WaitGroup
			wg.Add(size)
			limiter := common.NewLimit(20)
			for _, e := range appCheckOperators {
				appCheckOperator := e
				limiter.Run(func() {
					defer wg.Done()
					appCheckOperator.Check()
				})
			}

			wg.Wait()
		}
		return nil
	})
	go func() {
		timeTicker.Start()
	}()
	return timeTicker
}

func FetchAllCheckOperators() ([]AppCheckOperator, error) {
	dingTokens := common.GetLocalConfigInstance().Health.DingTokens
	appCheckInfos, err := appdao.GetAllAppCheckInfos()
	if err != nil {
		return nil, err
	}

	var appCheckInfoMap = make(map[string]*AppCheckOperator)
	if len(appCheckInfos) <= 0 {
		return nil, nil
	}

	var appNames []string
	for _, item := range appCheckInfos {
		appNames = append(appNames, item.AppName)
		port, _ := strconv.Atoi(item.HealthCheckUrl)
		appCheckInfoVO := AppCheckOperator{
			AppId:           item.AppId,
			AppName:         item.AppName,
			HealthPort:      port,
			HealthCheckPath: item.HealthCheckPath,
			HealthCheckType: item.HealthCheckType,
		}

		appCheckInfoMap[item.AppName] = &appCheckInfoVO
	}

	containers, err := containerdao.FetchSimpleContainersByCondition(appNames, nil)
	if err != nil {
		return nil, err
	}

	alarmConfigMap, err := alarmconfigdao.SearchByAppNameMap(appNames)
	if err != nil {
		return nil, err
	}

	minBefore := time.Now().Add(-6 * time.Minute)
	deployLogMap, err := deploylogdao.SearchByAppNames(appNames, &minBefore)

	if err != nil {
		return nil, err
	}

	if len(containers) <= 0 {
		return convert2Array(appCheckInfoMap), nil
	}

	var nodeMap = make(map[uint]byte)
	var appContainerMap = make(map[string]*[]containerdao.Container)
	for _, c := range containers {
		nodeId := c.NodeId
		_, idExists := nodeMap[nodeId]
		if !idExists {
			nodeMap[c.NodeId] = 0x01
		}

		appName := c.ContainerName
		acs, appExists := appContainerMap[appName]
		if !appExists {
			acs = &[]containerdao.Container{}
			appContainerMap[appName] = acs
		}

		*acs = append(*acs, c)
	}

	var nodeIds = make([]uint, 0)
	for k, _ := range nodeMap {
		nodeIds = append(nodeIds, k)
	}

	dbNodeMap, err := nodedao.FetchNodeMapByIds(nodeIds)
	for k, v := range appCheckInfoMap {
		appOperator := v
		appName := k
		alarmConfig, ce := alarmConfigMap[appName]
		if !ce {
			alarmConfig = alarmconfigdao.AlarmConfig{}
			alarmConfig.SetTokenList(dingTokens)
			alarmConfig.AppName = appName
			alarmConfig.Enable = true
			alarmConfigMap[appName] = alarmConfig
		} else {
			if strings.Trim(alarmConfig.AlarmToken, " ") == "" {
				alarmConfig.SetTokenList(dingTokens)
			}
		}

		f := &EnableCheckFilter{alarmConfig.Enable}
		appOperator.AddFilter(f)

		containerList, ok := appContainerMap[appName]
		if ok && len(*containerList) > 0 {
			var instanceOperators []InstanceCheckOperator
			for _, c := range *containerList {
				node, e := dbNodeMap[c.NodeId]
				if !e {
					continue
				}

				var ipEnable = true
				ipMap, ok := deployLogMap[appName]
				if ok {
					_, ok = ipMap[node.Ip]
					if ok {
						ipEnable = false
					}
				}

				ico := InstanceCheckOperator{
					AppName:         appName,
					Ip:              node.Ip,
					Port:            v.HealthPort,
					NodeUrl:         node.Url,
					ContainerId:     c.ContainerId,
					HealthCheckPath: v.HealthCheckPath,
					HealthCheckType: v.HealthCheckType,
				}

				//var nacosDownProcessor CheckProcessor = &NacosDownProcessor{
				//	AppName: appName,
				//	Ip:      ico.Ip,
				//}

				var dockerRestartProcessor CheckProcessor = &DockerRestartProcessor{
					AppName:     appName,
					Instance:    ico.Ip,
					Url:         node.Url,
					ContainerId: c.ContainerId,
					Restart:     alarmConfig.Restart,
				}

				var dingtalkAlarmProcessor CheckProcessor = &DingtalkAlarmProcessor{
					AppName:  appName,
					Instance: ico.fetchInstance(),
					Token:    alarmConfig.GetRandToken(),
				}

				var phoneReceivers []string
				if len(alarmConfig.GetReceiverList()) > 0 {
					phoneReceivers = alarmConfig.GetReceiverList()
				} else {
					phoneReceivers = common.GetLocalConfigInstance().Health.PhoneReceivers
				}

				var phoneAlarmProcessor CheckProcessor = &PhoneAlarmProcessor{
					Receivers: phoneReceivers,
					AppName:   appName,
					Enable:    common.GetLocalConfigInstance().Health.PhoneEnable,
				}

				var recordCheckProcessor CheckProcessor = &RecordProcessor{
					AppName:  appName,
					Instance: ico.fetchInstance(),
				}

				var mulitProcessor CheckProcessor = &MulitProcessor{
					Enable:     ipEnable,
					Processors: []CheckProcessor{recordCheckProcessor /*nacosDownProcessor,*/, dingtalkAlarmProcessor, phoneAlarmProcessor, dockerRestartProcessor},
				}

				checkProcessors := []CheckProcessor{
					mulitProcessor,
				}

				ico.CheckProcessors = checkProcessors
				instanceOperators = append(instanceOperators, ico)
			}

			appOperator.InstancesCheckOperators = instanceOperators
		}
	}

	return convert2Array(appCheckInfoMap), nil
}

func convert2Array(appCheckInfoMap map[string]*AppCheckOperator) []AppCheckOperator {
	if len(appCheckInfoMap) <= 0 {
		return make([]AppCheckOperator, 0)
	}

	var result []AppCheckOperator
	for _, v := range appCheckInfoMap {
		result = append(result, *v)
	}

	return result
}

func SearchAppHealthCheck(appName string, pageNo, pageSize int) (*common.Paginate, error) {
	page, err := appdao.SearchAppHealth(appName, pageNo, pageSize)
	if err != nil {
		return nil, err
	}

	if page.Total <= 0 {
		page.SetList([]AppCheckDTO{})
		return page, nil
	}

	appHealthInfos := page.List.([]appdao.AppCheckInfo)
	if len(appHealthInfos) <= 0 {
		page.SetList([]AppCheckDTO{})
		return page, nil
	}

	var appNames []string
	var appCheckDtos []*AppCheckDTO
	var appCheckMap = make(map[string]*AppCheckDTO, 0)

	for _, e := range appHealthInfos {
		appNames = append(appNames, e.AppName)
		appCheckDto := AppCheckDTO{
			AppId:      e.AppId,
			AppName:    e.AppName,
			Port:       e.HealthCheckUrl,
			HealthType: e.HealthCheckType,
			HealthPath: e.HealthCheckPath,
		}

		appCheckMap[e.AppName] = &appCheckDto
		appCheckDtos = append(appCheckDtos, &appCheckDto)
	}

	apps, err := appdao.GetAppsByNames(appNames)
	if err != nil {
		return nil, err
	}

	for _, a := range apps {
		check, ok := appCheckMap[a.AppName]
		if ok {
			if a.ServiceName.Valid {
				check.ServiceName = a.ServiceName.String
			}
		}
	}

	containers, err := containerdao.FetchSimpleContainersByCondition(appNames, nil)
	if err != nil {
		return nil, err
	}

	if len(containers) <= 0 {
		page.SetList(appCheckDtos)
		return page, nil
	}

	var nodeMap = make(map[uint]byte)
	var appContainerMap = make(map[string]*[]containerdao.Container)

	for _, c := range containers {
		nodeId := c.NodeId
		_, idExists := nodeMap[nodeId]
		if !idExists {
			nodeMap[c.NodeId] = 0x01
		}

		appName := c.ContainerName
		acs, appExists := appContainerMap[appName]
		if !appExists {
			acs = &[]containerdao.Container{}
			appContainerMap[appName] = acs
		}

		*acs = append(*acs, c)
	}

	var nodeIds = make([]uint, 0)
	for k, _ := range nodeMap {
		nodeIds = append(nodeIds, k)
	}

	dbNodeMap, err := nodedao.FetchNodeMapByIds(nodeIds)

	healthStatuses, _ := healthstatusdao.SearchByAppNames(appNames)
	alarmConfigs, _ := alarmconfigdao.SearchByAppNames(appNames)
	configMap := make(map[string]alarmconfigdao.AlarmConfig)
	if len(alarmConfigs) > 0 {
		for _, e := range alarmConfigs {
			configMap[e.AppName] = e
		}
	}

	healthStatusMap := make(map[string]healthstatusdao.HealthStatus, 0)
	keyFormat := "%s_%s"
	if healthStatuses != nil && len(healthStatuses) > 0 {
		for _, e := range healthStatuses {
			key := fmt.Sprintf(keyFormat, e.AppName, e.Instance)
			healthStatusMap[key] = e
		}
	}

	for _, item := range appCheckDtos {
		alarmConfig, ok := configMap[item.AppName]
		var alarmConfigDto *AlarmConfigDTO
		if ok {
			item.Enable = alarmConfig.Enable
			alarmConfigDto = &AlarmConfigDTO{
				Id:         alarmConfig.Id,
				AppName:    alarmConfig.AppName,
				Enable:     alarmConfig.Enable,
				AlarmToken: alarmConfig.AlarmToken,
				Receivers:  alarmConfig.Receivers,
				Restart:    alarmConfig.Restart,
			}
		} else {
			item.Enable = true
		}

		if alarmConfigDto != nil {
			item.AlarmConfig = alarmConfigDto
		}

		containers, ok := appContainerMap[item.AppName]
		if !ok {
			continue
		}

		if len(*containers) <= 0 {
			continue
		}

		var instances []InstanceDTO
		var modifiedDate *time.Time
		for _, c := range *containers {
			nodeId := c.NodeId
			node, ok := dbNodeMap[nodeId]
			if !ok {
				continue
			}

			port, _ := strconv.Atoi(item.Port)
			instance := InstanceDTO{
				Ip:   node.Ip,
				Port: port,
			}
			key := fmt.Sprintf(keyFormat, c.ContainerName, instance.GetInstance())
			healthStatus, ok := healthStatusMap[key]
			if ok {
				instance.Status = healthStatus.HealthStatus
				if modifiedDate == nil {
					modifiedDate = healthStatus.GmtModified
				} else {
					if modifiedDate.Before(*healthStatus.GmtModified) {
						modifiedDate = healthStatus.GmtModified
					}
				}
			}
			instances = append(instances, instance)
		}

		if modifiedDate != nil {
			item.GmtModified = modifiedDate.Format(common.DefaultTimeFormat)
		}
		item.Instances = instances
	}

	page.SetList(appCheckDtos)
	return page, nil
}
