package appservice

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/servicelineservice"
	"fmt"
	"gorm.io/gorm/clause"
)

const (
	AppTab         = "app"
	AppTemplateTab = "app_template"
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

func GetAllApp() ([]App, error) {
	var result []App
	db := service.GetPool().Table(AppTab)
	err := db.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func AddApp(app *App) (uint, error) {
	db := service.GetPool().Table(AppTab)
	err := db.Create(app).Error
	if err != nil {
		return 0, err
	}

	return app.Id, nil
}

func ModifyApp(app *App) (bool, error) {
	db := service.GetPool().Table(AppTab)
	err := db.Where("id=?", app.Id).UpdateColumns(app).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func DelApp(id uint64) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from app where id=?", id).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddApps(apps []App) (bool, error) {
	db := service.GetPool().Table(AppTab)
	err := db.CreateInBatches(apps, len(apps)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func UpdateApps(apps []App) (bool, error) {
	db := service.GetPool().Table(AppTab)

	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"image_path", "img_version", "app_status", "gmt_modified", "resources"}),
	}).Create(&apps).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func SearchApps(appName string, pageNo, pageSize int) (*common.Paginate, error) {
	db := service.GetPool().Table(AppTab)

	if appName != "" {
		db = db.Where("app_name like ?", appName+"%")
	}
	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return nil, err
	}
	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var appList []App
	db.Order("id desc")
	err = db.Scopes(service.PaginateHandler(&paginate)).Find(&appList).Error
	if err != nil {
		return nil, err
	}

	serviceLineIds := make([]uint, 0)
	for _, app := range appList {
		if app.ServiceLineId > 0 {
			serviceLineIds = append(serviceLineIds, app.ServiceLineId)
		}
	}

	var serviceLineMap map[uint]servicelineservice.ServiceLine
	if len(serviceLineIds) > 0 {
		serviceLineMap, _ = servicelineservice.LoadByIds(serviceLineIds)
	}

	var appVOList []model.AppVO
	for _, app := range appList {
		vo := model.AppVO{
			Id:            app.Id,
			AppName:       app.AppName,
			ServiceName:   app.GetServiceName(),
			ServiceLineId: app.ServiceLineId,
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
	return &paginate, nil
}

func CountByLine(serviceLineId uint64) (int64, error) {
	var count int64
	db := service.GetPool().Table(AppTab)
	err := db.Where("service_line_id=?", serviceLineId).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func GetAppNamesServiceLineIds(serviceLineIds []uint) ([]string, error) {
	var appNames []string
	db := service.GetPool()
	err := db.Raw("select app_name from "+AppTab+" where service_line_id in ?", serviceLineIds).Find(&appNames).Error
	if err != nil {
		return nil, err
	}

	return appNames, nil
}

func GetAppsByNames(appNames []string) ([]App, error) {
	var appList []App
	db := service.GetPool().Table(AppTab)
	err := db.Where("app_name in ?", appNames).Find(&appList).Error
	if err != nil {
		return nil, err
	}

	return appList, nil
}

func GetAppByName(appName string) (*App, error) {
	var app App
	db := service.GetPool().Table(AppTab)
	err := db.Where("app_name = ?", appName).Find(&app).Error
	if err != nil {
		return nil, err
	}

	if app == (App{}) {
		return nil, common.OpsError("appName:" + appName + "不存在")
	}

	return &app, nil
}

func GetAppById(id uint) (*App, error) {
	db := service.GetPool()
	tab := db.Table(AppTab)
	var app App
	err := tab.Where("id=?", id).Find(&app).Error
	if err != nil {
		return nil, err
	}

	return &app, nil
}

func GetAppTemplate(appId uint) (*AppTemplate, error) {
	db := service.GetPool()
	templateTab := db.Table(AppTemplateTab)
	var template AppTemplate
	err := templateTab.Where("app_id=?", appId).Limit(1).Find(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func AddAppTemplate(template *AppTemplate) (uint, error) {
	db := service.GetPool()
	tab := db.Table(AppTemplateTab)
	err := tab.Create(template).Error
	if err != nil {
		return 0, err
	}

	return template.Id, nil
}

func EditAppTemplate(template *AppTemplate, selects ...string) (bool, error) {
	db := service.GetPool()
	tab := db.Table(AppTemplateTab)
	if selects != nil && len(selects) > 0 {
		tab = tab.Select(selects)
	}
	err := tab.UpdateColumns(template).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetAppTemplateVO(appId uint) (*AppTemplateVO, error) {
	app, err := GetAppById(appId)
	if err != nil {
		return nil, err
	}

	template, err := GetAppTemplate(appId)
	var result AppTemplateVO
	if err != nil || *template == (AppTemplate{}) {
		result = AppTemplateVO{
			AppId:   appId,
			AppName: app.AppName,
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

	//now := time.Now()
	//envs := map[string]string{
	//	"JAVA_OPS": "--Xms2g --Xmx2g",
	//	"serverId": "1",
	//}
	//
	//portInfo := PortInfo{
	//	PublicPort:  9988,
	//	PrivatePort: 9987,
	//}
	//
	//healthConfig := HealthConfigVO{
	//	Test:        "/health_check_prod.sh",
	//	Interval:    300,
	//	StartPeriod: 180,
	//	Timeout:     30,
	//	Retries:     2,
	//}
	//mountInfo := MountInfo{
	//	Source:      "/home/lyzh/logs/prod_usercenter",
	//	Destination: "/logs",
	//}
	//mounts := []MountInfo{
	//	mountInfo,
	//}
	//
	//ports := []PortInfo{portInfo}
	//vo := AppTemplateVO{
	//	AppId:         1,
	//	Id:            1,
	//	AppName:       "Test",
	//	NetworkModel:  "host",
	//	StopWait:      60,
	//	AutoDown:      true,
	//	Image:         "online/operation",
	//	RestartPolicy: "default",
	//	GmtModified:   &now,
	//	GmtCreate:     &now,
	//	Envs:          envs,
	//	Ports:         ports,
	//	HealthConfig:  &healthConfig,
	//	HealthEnable:  true,
	//	Mounts:        mounts,
	//}
	return &result, nil
}
