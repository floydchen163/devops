package deploydao

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/commondao"
	"devops/src/dao/userlinedao"
	"devops/src/dao/userroledao"
	"gorm.io/gorm"
	"time"
)

const ApplyDeployTab = "apply_deploy"
const ApplyDeployExtTab = "apply_deploy_ext"

func SaveDeployApply(apply *DeployApply) (uint, error) {
	db := commondao.GetPool()
	if err := db.Table(ApplyDeployTab).Create(apply).Error; err != nil {
		return 0, err
	}
	return apply.Id, nil
}

func SaveDeployApplyExt(ext *DeployApplyExt) (bool, error) {
	db := commondao.GetPool()
	if err := db.Table(ApplyDeployExtTab).Create(ext).Error; err != nil {
		return false, err
	}
	return true, nil
}

func UpdateDeployApplyExt(ext *DeployApplyExt, selects ...string) (bool, error) {
	db := commondao.GetPool()
	table := db.Table(ApplyDeployExtTab)
	if len(selects) > 0 {
		table = table.Select(selects)
	}
	err := table.Where("id=?", ext.Id).UpdateColumns(ext).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func LoadDeployApplyExtById(id uint) (*DeployApplyExt, error) {
	db := commondao.GetPool()
	deployApplyExt := DeployApplyExt{}
	err := db.Table(ApplyDeployExtTab).Where("id=?", id).Find(&deployApplyExt).Error
	if err != nil {
		return nil, err
	}

	return &deployApplyExt, nil
}

func LoadById(id uint64) (*DeployApply, error) {
	db := commondao.GetPool()
	deployApply := DeployApply{}
	err := db.Table(ApplyDeployTab).Where("id=?", id).Find(&deployApply).Error
	if err != nil {
		return nil, err
	}

	if deployApply == (DeployApply{}) {
		return nil, common.OpsError("记录不存在，请确认")
	}

	return &deployApply, nil
}

func LoadDeployApplyByCondition(appName, imageVersion string, statusList []common.DeployStatus) (*DeployApply, error) {
	db := commondao.GetPool()
	deployApply := DeployApply{}
	err := db.Table(ApplyDeployTab).Where("app_name = ? and image_version = ? and status in ?", appName, imageVersion, statusList).Find(&deployApply).Error
	if err != nil {
		return nil, err
	}

	if deployApply == (DeployApply{}) {
		return nil, nil
	}

	return &deployApply, nil
}

func CountDeploys(userId uint, statusList []common.DeployStatus, appNames []string, appName string, fromDate, endDate *time.Time) (int64, error) {
	var count int64
	db := commondao.GetPool().Table(ApplyDeployTab)
	whereClause := gorm.Expr("1=1")
	if userId != 0 {
		whereClause = gorm.Expr("? and apply_id = ?", whereClause, userId)
	}

	if statusList != nil && len(statusList) > 0 {
		whereClause = gorm.Expr("? and status in ?", whereClause, statusList)
	}

	if appNames != nil && len(appNames) > 0 {
		whereClause = gorm.Expr("? and app_name in ?", whereClause, appNames)
	}

	if appName != "" {
		whereClause = gorm.Expr("? and app_name like ?", whereClause, appName+"%")
	}

	if fromDate != nil && endDate != nil {
		whereClause = gorm.Expr("? and gmt_modified >= ? and gmt_modified <= ?", whereClause, fromDate, endDate)
	}

	db = db.Clauses(whereClause)
	err := db.Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func DeleteDeployRecord(id uint64) bool {
	db := commondao.GetPool()
	db.Exec("delete from apply_deploy where id=?", id)
	return true
}

// 修改用户信息
func ModifyDeployInfo(deploy *DeployApply) (bool, error) {
	db := commondao.GetPool()
	err := db.Table(ApplyDeployTab).Where("id=?", deploy.Id).UpdateColumns(deploy).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func BatchUpdateStatus(status common.DeployStatus, reason string, ids []uint) int64 {
	db := commondao.GetPool()
	db = db.Exec("update apply_deploy set status=?, reject_reason = ?, gmt_modified = now() where id in ?", status, reason, ids)
	return db.RowsAffected
}

func CountApplyDeployByUserId(userId uint64) (int, error) {
	db := commondao.GetPool()
	var count int64
	err := db.Table(ApplyDeployTab).Where("apply_id=? or operator_id=?", userId, userId).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func SearchUserDeploys(ext userroledao.UserRoleExt, appName string, statusList []common.DeployStatus, fromDate, endDate *time.Time, pageNo, pageSize int) (*common.Paginate, error) {
	inputUserId := ext.UserId
	roleName := ext.RoleName
	var userId uint
	appNames := make([]string, 0)
	if roleName == common.DefaultAdmin {
		userId = 0
		appNames = nil
	} else if roleName == common.DefaultRpm {
		userId = 0
		inputUserIds := make([]uint, 1)
		inputUserIds = append(inputUserIds, inputUserId)
		serviceLineUserMap, err := userlinedao.GetUserServiceLines(inputUserIds)
		if err != nil {
			return nil, err
		}
		// 未设置业务线，无记录显示
		if len(serviceLineUserMap) <= 0 {
			paginate := common.Paginate{
				PageNum:  pageNo,
				Total:    0,
				PageSize: pageSize,
			}
			paginate.SetList([]DeployApply{})
			return &paginate, nil
		}
		serviceLineIds, exists := serviceLineUserMap[inputUserId]
		if exists {
			appNames, _ = appdao.GetAppNamesServiceLineIds(serviceLineIds)
		}
	} else {
		userId = inputUserId
		inputUserIds := make([]uint, 1)
		inputUserIds = append(inputUserIds, inputUserId)
		serviceLineUserMap, err := userlinedao.GetUserServiceLines(inputUserIds)
		if err != nil {
			return nil, err
		}
		serviceLineIds, exists := serviceLineUserMap[inputUserId]
		if exists {
			appNames, _ = appdao.GetAppNamesServiceLineIds(serviceLineIds)
		}
	}

	count, err := CountDeploys(userId, statusList, appNames, appName, fromDate, endDate)
	if err != nil {
		return nil, err
	}

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var deployList []DeployApply

	db := commondao.GetPool().Table(ApplyDeployTab)

	whereClause := gorm.Expr("1=1")
	if userId != 0 {
		whereClause = gorm.Expr("? and apply_id = ?", whereClause, userId)
	}

	if len(statusList) > 0 {
		whereClause = gorm.Expr("? and status in ?", whereClause, statusList)
	}

	if appNames != nil && len(appNames) > 0 {
		whereClause = gorm.Expr("? and app_name in ?", whereClause, appNames)
	}

	if appName != "" {
		whereClause = gorm.Expr("? and app_name like ?", whereClause, appName+"%")
	}

	if fromDate != nil && endDate != nil {
		whereClause = gorm.Expr("? and gmt_modified >= ? and gmt_modified <= ?", whereClause, fromDate, endDate)
	}

	db.Clauses(whereClause).Order("gmt_modified desc")
	db.Scopes(commondao.PaginateHandler(&paginate)).Find(&deployList)
	paginate.SetList(deployList)
	return &paginate, nil
}
