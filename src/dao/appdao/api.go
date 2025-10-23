package appdao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	AppTab         = "app"
	AppTemplateTab = "app_template"
)

func EditAppTemplate(template *AppTemplate, selects ...string) (bool, error) {
	db := commondao.GetPool()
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

func GetAppTemplate(appId uint) (*AppTemplate, error) {
	db := commondao.GetPool()
	templateTab := db.Table(AppTemplateTab)
	var template AppTemplate
	err := templateTab.Where("app_id=?", appId).Limit(1).Find(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func DelAppTemplate(appId uint64) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+AppTemplateTab+" where app_id=?", appId).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddAppTemplate(template *AppTemplate) (uint, error) {
	db := commondao.GetPool()
	tab := db.Table(AppTemplateTab)
	err := tab.Create(template).Error
	if err != nil {
		return 0, err
	}

	return template.Id, nil
}

func HasSeq(appId uint) (bool, error) {
	db := commondao.GetPool()
	templateTab := db.Table(AppTemplateTab)
	var hasSeq bool
	err := templateTab.Select("has_seq").Where("app_id=?", appId).Limit(1).Find(&hasSeq).Error
	if err != nil {
		return false, err
	}
	return hasSeq, nil
}

func GetAppByName(appName string) (*App, error) {
	var app App
	db := commondao.GetPool().Table(AppTab)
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
	db := commondao.GetPool()
	tab := db.Table(AppTab)
	var app App
	err := tab.Where("id=?", id).Find(&app).Error
	if err != nil {
		return nil, err
	}

	return &app, nil
}

func GetAppNamesServiceLineIds(serviceLineIds []uint) ([]string, error) {
	var appNames []string
	db := commondao.GetPool()
	err := db.Raw("select app_name from "+AppTab+" where service_line_id in ?", serviceLineIds).Find(&appNames).Error
	if err != nil {
		return nil, err
	}

	return appNames, nil
}

func GetAppsByNames(appNames []string) ([]App, error) {
	var appList []App
	db := commondao.GetPool().Table(AppTab)
	err := db.Where("app_name in ?", appNames).Find(&appList).Error
	if err != nil {
		return nil, err
	}

	return appList, nil
}

func GetAppsByIds(ids []uint64) ([]App, error) {
	var appList []App
	db := commondao.GetPool().Table(AppTab)
	records := db.Where("id in ?", ids).Find(&appList)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return appList, nil
}

func GetAppInfosServiceLine(serviceLineIds []uint64) ([]App, error) {
	var appList []App
	db := commondao.GetPool().Table(AppTab)
	records := db.Where("service_line_id in ?", serviceLineIds).Find(&appList)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected == 0 {
		return nil, nil
	}

	return appList, nil
}

func CountByLine(serviceLineId uint64) (int64, error) {
	var count int64
	db := commondao.GetPool().Table(AppTab)
	err := db.Where("service_line_id=?", serviceLineId).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func UpdateApps(apps []App, selects []string) (bool, error) {
	db := commondao.GetPool().Table(AppTab)

	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns(selects),
	}).Create(&apps).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func DelApp(id uint64) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+AppTab+" where id=?", id).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddApps(apps []App) (bool, error) {
	db := commondao.GetPool().Table(AppTab)
	err := db.CreateInBatches(apps, len(apps)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func AddApp(app *App) (uint, error) {
	db := commondao.GetPool().Table(AppTab)
	err := db.Create(app).Error
	if err != nil {
		return 0, err
	}

	return app.Id, nil
}

func ModifyApp(app *App, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(AppTab)
	if selects != nil && len(selects) > 0 {
		db.Select(selects)
	}
	err := db.Where("id=?", app.Id).UpdateColumns(app).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func GetAllApp() ([]App, error) {
	var result []App
	db := commondao.GetPool().Table(AppTab)
	err := db.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func SearchApps(appName string, lineIds []uint, pageNo, pageSize int) (*common.Paginate, error) {
	db := commondao.GetPool()
	tab := db.Table(AppTab)
	whereClause := gorm.Expr("1=1")
	if appName != "" {
		whereClause = gorm.Expr("? and app_name like ?", whereClause, "%"+appName+"%")
	}
	if lineIds != nil && len(lineIds) > 0 {
		whereClause = gorm.Expr("? and service_line_id in ?", whereClause, lineIds)
	}
	tab.Clauses(whereClause)

	var count int64
	err := tab.Count(&count).Error
	if err != nil {
		return nil, err
	}
	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var appList []App
	tab.Order("gmt_modified desc, id desc")
	err = tab.Scopes(commondao.PaginateHandler(&paginate)).Find(&appList).Error
	if err != nil {
		return nil, err
	}

	paginate.SetList(appList)
	return &paginate, nil
}

func GetAllAppCheckInfos() ([]AppCheckInfo, error) {
	var result []AppCheckInfo
	db := commondao.GetPool().Table(AppTemplateTab).Select(
		"app_id",
		"app_name",
		"health_check_url",
		"health_check_type",
		"health_check_path",
	)
	err := db.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func SearchAppHealth(appName string, pageNo, pageSize int) (*common.Paginate, error) {
	db := commondao.GetPool()
	tab := db.Table(AppTemplateTab)
	whereClause := gorm.Expr("1=1")
	if appName != "" {
		whereClause = gorm.Expr("? and app_name like ?", whereClause, "%"+appName+"%")
	}
	tab.Clauses(whereClause)

	var count int64
	err := tab.Count(&count).Error
	if err != nil {
		return nil, err
	}
	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var result []AppCheckInfo
	tab.Order("id desc")
	err = tab.Scopes(commondao.PaginateHandler(&paginate)).Select(
		"app_id",
		"app_name",
		"health_check_url",
		"health_check_type",
		"health_check_path",
	).Find(&result).Error
	if err != nil {
		return nil, err
	}

	paginate.SetList(result)
	return &paginate, nil
}
