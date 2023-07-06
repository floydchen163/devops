package appservice

import (
	"database/sql"
	"devops/src/common"
	"devops/src/kubesphere"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/servicelineservice"
	"gorm.io/gorm/clause"
	"time"
)

const AppTab = "app"

func SyncAppInfos() {
	go func() {
		timeTicker := common.TimeTicker{
			Ticker: time.NewTicker(5 * time.Minute),
			Runner: doSyncApp,
		}
		timeTicker.Start()
	}()
}

func doSyncApp() error {
	apps, err := GetAllApp()
	if err != nil {
		return err
	}

	dbAppMap := make(map[string]App)
	for i, app := range apps {
		dbAppMap[app.AppName] = apps[i]
	}

	pageNo := "1"
	pageSize := common.DefaultOnePageSize
	resources1, err := kubesphere.GetResourceInfos(common.DefaultDeployments, "", "", pageNo, pageSize, "")
	if err != nil {
		return err
	}

	addList := make([]App, 0)
	updateList := make([]App, 0)
	now := time.Now()
	for _, e := range resources1.Items {
		appName := e.GetDeployName()
		if appName == "" {
			continue
		}

		imagePath := ""
		imgVersion := ""
		var appStatus uint = 0
		di := e.GetDeployInfo()
		if di != nil {
			imagePath = di.GetImagePath()
			imgVersion = di.GetImgVersion()
			if di.Replicas > 0 {
				appStatus = 1
			} else {
				appStatus = 0
			}
		}

		dbApp, exists := dbAppMap[appName]
		if !exists {
			app := App{
				AppName:     appName,
				ImagePath:   imagePath,
				AppStatus:   appStatus,
				GmtModified: &now,
				GmtCreate:   &now,
				Resources:   common.DefaultDeployments,
			}
			addList = append(addList, app)
		} else {
			imgVersionNull := sql.NullString{
				Valid:  imgVersion != "",
				String: imgVersion,
			}

			app := App{
				Id:            dbApp.Id,
				AppName:       dbApp.AppName,
				ServiceLineId: dbApp.ServiceLineId,
				ImagePath:     imagePath,
				ImgVersion:    imgVersionNull,
				AppStatus:     appStatus,
				Resources:     common.DefaultDeployments,
				GmtCreate:     &now,
				GmtModified:   &now,
			}

			updateList = append(updateList, app)
		}
	}

	resources2, err := kubesphere.GetResourceInfos(common.DefaultStatefulSets, "", "", pageNo, pageSize, "")
	if err != nil {
		return err
	}

	for _, e := range resources2.Items {
		appName := e.GetDeployName()
		if appName == "" {
			continue
		}

		imagePath := ""
		imgVersion := ""
		var appStatus uint = 0
		di := e.GetDeployInfo()
		if di != nil {
			imagePath = di.GetImagePath()
			imgVersion = di.GetImgVersion()
			if di.Replicas > 0 {
				appStatus = 1
			} else {
				appStatus = 0
			}
		}

		dbApp, exists := dbAppMap[appName]
		if !exists {
			app := App{
				AppName:     appName,
				ImagePath:   imagePath,
				AppStatus:   appStatus,
				GmtModified: &now,
				GmtCreate:   &now,
				Resources:   common.DefaultStatefulSets,
			}
			addList = append(addList, app)
		} else {
			imgVersionNull := sql.NullString{
				Valid:  imgVersion != "",
				String: imgVersion,
			}

			app := App{
				Id:            dbApp.Id,
				AppName:       dbApp.AppName,
				ServiceLineId: dbApp.ServiceLineId,
				ImagePath:     imagePath,
				ImgVersion:    imgVersionNull,
				AppStatus:     appStatus,
				GmtCreate:     &now,
				GmtModified:   &now,
				Resources:     common.DefaultStatefulSets,
			}

			updateList = append(updateList, app)
		}
	}

	if len(addList) > 0 {
		AddApps(addList)
	}

	if len(updateList) > 0 {
		UpdateApps(updateList)
	}
	return nil
}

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
