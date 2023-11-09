package appservice

import (
	"database/sql"
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/containerdao"
	"devops/src/dao/linedao"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"fmt"
)

var (
	log = logger.GetInstance()
)

//func SyncAppInfos() {
//	timeTicker := common.TimeTicker{
//		Ticker: time.NewTicker(5 * time.Minute),
//		Runner: doSyncApp,
//	}
//	go func() {
//		timeTicker.Start()
//	}()
//}

//func doSyncApp() error {
//	apps, err := GetAllApp()
//	if err != nil {
//		return err
//	}
//
//	dbAppMap := make(map[string]App)
//	for i, app := range apps {
//		dbAppMap[app.AppName] = apps[i]
//	}
//
//	pageNo := "1"
//	pageSize := common.DefaultOnePageSize
//	resources1, err := kubesphere.GetResourceInfos(common.DefaultDeployments, "", "", pageNo, pageSize, "")
//	if err != nil {
//		return err
//	}
//
//	addList := make([]App, 0)
//	updateList := make([]App, 0)
//	now := time.Now()
//	for _, e := range resources1.Items {
//		appName := e.GetDeployName()
//		if appName == "" {
//			continue
//		}
//
//		imagePath := ""
//		imgVersion := ""
//		var appStatus uint = 0
//		di := e.GetDeployInfo()
//		if di != nil {
//			imagePath = di.GetImagePath()
//			imgVersion = di.GetImgVersion()
//			if di.Replicas > 0 {
//				appStatus = 1
//			} else {
//				appStatus = 0
//			}
//		}
//
//		dbApp, exists := dbAppMap[appName]
//		if !exists {
//			app := App{
//				AppName:     appName,
//				ImagePath:   imagePath,
//				AppStatus:   appStatus,
//				GmtModified: &now,
//				GmtCreate:   &now,
//				Resources:   common.DefaultDeployments,
//			}
//			addList = append(addList, app)
//		} else {
//			imgVersionNull := sql.NullString{
//				Valid:  imgVersion != "",
//				String: imgVersion,
//			}
//
//			app := App{
//				Id:            dbApp.Id,
//				AppName:       dbApp.AppName,
//				ServiceLineId: dbApp.ServiceLineId,
//				ImagePath:     imagePath,
//				ImgVersion:    imgVersionNull,
//				AppStatus:     appStatus,
//				Resources:     common.DefaultDeployments,
//				GmtCreate:     &now,
//				GmtModified:   &now,
//			}
//
//			updateList = append(updateList, app)
//		}
//	}
//
//	resources2, err := kubesphere.GetResourceInfos(common.DefaultStatefulSets, "", "", pageNo, pageSize, "")
//	if err != nil {
//		return err
//	}
//
//	for _, e := range resources2.Items {
//		appName := e.GetDeployName()
//		if appName == "" {
//			continue
//		}
//
//		imagePath := ""
//		imgVersion := ""
//		var appStatus uint = 0
//		di := e.GetDeployInfo()
//		if di != nil {
//			imagePath = di.GetImagePath()
//			imgVersion = di.GetImgVersion()
//			if di.Replicas > 0 {
//				appStatus = 1
//			} else {
//				appStatus = 0
//			}
//		}
//
//		dbApp, exists := dbAppMap[appName]
//		if !exists {
//			app := App{
//				AppName:     appName,
//				ImagePath:   imagePath,
//				AppStatus:   appStatus,
//				GmtModified: &now,
//				GmtCreate:   &now,
//				Resources:   common.DefaultStatefulSets,
//			}
//			addList = append(addList, app)
//		} else {
//			imgVersionNull := sql.NullString{
//				Valid:  imgVersion != "",
//				String: imgVersion,
//			}
//
//			app := App{
//				Id:            dbApp.Id,
//				AppName:       dbApp.AppName,
//				ServiceLineId: dbApp.ServiceLineId,
//				ImagePath:     imagePath,
//				ImgVersion:    imgVersionNull,
//				AppStatus:     appStatus,
//				GmtCreate:     &now,
//				GmtModified:   &now,
//				Resources:     common.DefaultStatefulSets,
//			}
//
//			updateList = append(updateList, app)
//		}
//	}
//
//	if len(addList) > 0 {
//		AddApps(addList)
//	}
//
//	if len(updateList) > 0 {
//		UpdateApps(updateList)
//	}
//	return nil
// }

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

	containers, _ := containerdao.FetchContainersByCondition(appNames, []int{3})
	var nodeIdMap = make(map[uint]byte)
	var appNodeMap = make(map[string](*[]uint))
	for _, c := range containers {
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
		var nodeIps []string
		if ok {
			if len(*nn) > 0 {
				for _, e := range *nn {
					node, exits := nodeMap[e]
					if exits {
						nodeIps = append(nodeIps, node.Ip)
					}
				}
			}
		}

		vo := AppVO{
			Id:            app.Id,
			AppName:       app.AppName,
			ServiceName:   app.GetServiceName(),
			ServiceLineId: app.ServiceLineId,
			Ips:           nodeIps,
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
		}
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
		Id:            template.Id,
		AppId:         template.AppId,
		AppName:       template.AppName,
		Image:         template.Image,
		ServiceName:   serviceName,
		Mounts:        mounts,
		Ports:         ports,
		HealthConfig:  healthConfigVO,
		HealthEnable:  healthConfigVO != nil,
		NetworkMode:   template.NetworkMode,
		StopWait:      &template.CloseWait,
		RestartPolicy: template.RestartPolicy,
		Envs:          envs,
		GmtCreate:     template.GmtCreate.Format(common.DefaultTimeFormat),
		GmtModified:   template.GmtModified.Format(common.DefaultTimeFormat),
	}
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
	updateOjb := &appdao.App{
		Id:         app.Id,
		ImgVersion: iv,
	}

	return appdao.ModifyApp(updateOjb)
}
