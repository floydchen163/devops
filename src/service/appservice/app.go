package appservice

import (
	"devops/src/common"
	"devops/src/kubesphere"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/servicelineservice"
	"time"
)

const AppTab = "app"

func SyncAppInfos() {
	go func() {
		timeTicker := common.TimeTicker{
			Ticker: time.NewTicker(10 * time.Minute),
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
	for _, app := range apps {
		dbAppMap[app.AppName] = app
	}

	pageNo := "1"
	pageSize := common.DefaultOnePageSize
	resources, err := kubesphere.GetResourceInfos(common.DefaultDeployments, "", "", pageNo, pageSize, "")
	if err != nil {
		return err
	}

	appList := make([]App, 0)
	now := time.Now()
	for _, e := range resources.Items {
		appName := e.GetDeployName()
		if appName == "" {
			continue
		}

		_, exists := dbAppMap[appName]
		if !exists {
			app := App{
				AppName:     appName,
				GmtModified: &now,
				GmtCreate:   &now,
			}
			appList = append(appList, app)
		}
	}

	if len(appList) > 0 {
		AddApps(appList)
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

func DelApp(id uint) (bool, error) {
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
			ServiceName:   app.ServiceName,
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
