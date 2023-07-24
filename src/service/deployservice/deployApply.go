package deployservice

import (
	"database/sql"
	"devops/src/common"
	"devops/src/kubesphere"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/userlineservice"
	"devops/src/service/userservice"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"sync"
	"time"
)

const ApplyDeployTab = "apply_deploy"

var (
	appDeployCounterMap = sync.Map{}
)

func SaveDeployApply(apply *model.DeployApply) (bool, error) {
	db := service.GetPool()
	if err := db.Table(ApplyDeployTab).Create(apply).Error; err != nil {
		return false, err
	}
	return true, nil
}

func LoadById(id uint64) (*model.DeployApply, error) {
	db := service.GetPool()
	deployApply := model.DeployApply{}
	err := db.Table(ApplyDeployTab).Where("id=?", id).Find(&deployApply).Error
	if err != nil {
		return nil, err
	}

	if deployApply == (model.DeployApply{}) {
		return nil, common.OpsError("记录不存在，请确认")
	}

	return &deployApply, nil
}

func LoadDeployApplyByCondition(appName, imageVersion string, statusList []common.DeployStatus) (*model.DeployApply, error) {
	db := service.GetPool()
	deployApply := model.DeployApply{}
	err := db.Table(ApplyDeployTab).Where("app_name = ? and image_version = ? and status in ?", appName, imageVersion, statusList).Find(&deployApply).Error
	if err != nil {
		return nil, err
	}

	if deployApply == (model.DeployApply{}) {
		return nil, nil
	}

	return &deployApply, nil
}

func CountDeploys(userId uint, statusList []common.DeployStatus, appNames []string, appName string, fromDate, endDate *time.Time) (int64, error) {
	var count int64
	db := service.GetPool().Table(ApplyDeployTab)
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

func SearchUserDeploys(ext model.UserRoleExt, appName string, statusList []common.DeployStatus, fromDate, endDate *time.Time, pageNo, pageSize int) (*common.Paginate, error) {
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
		serviceLineUserMap, err := userlineservice.GetUserServiceLines(inputUserIds)
		if err != nil {
			return nil, err
		}
		serviceLineIds, exists := serviceLineUserMap[inputUserId]
		if exists {
			appNames, _ = appservice.GetAppNamesServiceLineIds(serviceLineIds)
		}
	} else {
		userId = inputUserId
		inputUserIds := make([]uint, 1)
		inputUserIds = append(inputUserIds, inputUserId)
		serviceLineUserMap, err := userlineservice.GetUserServiceLines(inputUserIds)
		if err != nil {
			return nil, err
		}
		serviceLineIds, exists := serviceLineUserMap[inputUserId]
		if exists {
			appNames, _ = appservice.GetAppNamesServiceLineIds(serviceLineIds)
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

	var deployList []model.DeployApply

	db := service.GetPool().Table(ApplyDeployTab)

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

	db.Clauses(whereClause).Order("id desc")
	db.Scopes(service.PaginateHandler(&paginate)).Find(&deployList)
	var resultList []model.DeployVO
	if len(deployList) <= 0 {
		paginate.SetList(resultList)
		return &paginate, nil
	}

	var userIds []uint
	for _, item := range deployList {
		applyId := item.ApplyId
		userIds = append(userIds, applyId)
		approvalId := item.OperatorId
		if approvalId != 0 {
			userIds = append(userIds, approvalId)
		}
	}

	users, err := userservice.GetUserList(userIds)
	userMap := make(map[uint]model.User)
	if err == nil {
		for _, item := range users {
			userMap[item.Id] = item
		}
	}

	for _, item := range deployList {
		appName := item.AppName
		user, exist := userMap[item.ApplyId]
		var showName = ""
		if exist {
			showName = user.GetNickName()
		}

		var approvalName = ""
		if item.OperatorId != 0 {
			operater, exist := userMap[item.OperatorId]
			if exist {
				approvalName = operater.GetNickName()
			}
		}

		rejectReason := item.RejectReason
		reason := ""
		if rejectReason.Valid {
			reason = rejectReason.String
		}

		deploy := model.DeployVO{
			Id:                  item.Id,
			AppName:             appName,
			ImageVersion:        item.ImageVersion,
			Replicas:            item.Replicas,
			ApplyId:             item.ApplyId,
			Description:         item.Description,
			Status:              item.Status,
			StatusShow:          common.GetDeployStatusShow(item.Status),
			OperatorId:          item.OperatorId,
			PublishTime:         item.PublishTime,
			GmtCreate:           item.GmtCreate,
			GmtModified:         item.GmtModified,
			CurrentReplicas:     item.FromReplicas,
			CurrentImageVersion: item.FromImageVersion,
			LastModified:        item.GmtModified.Format(common.DefaultTimeFormat),
			ApplyName:           showName,
			RejectReason:        reason,
			ApprovalName:        approvalName,
			Resources:           item.Resources,
		}
		resultList = append(resultList, deploy)
	}

	paginate.SetList(resultList)
	return &paginate, nil
}

func DeleteDeployRecord(id uint64) bool {
	db := service.GetPool()
	db.Exec("delete from apply_deploy where id=?", id)
	return true
}

// 修改用户信息
func ModifyDeployInfo(deploy *model.DeployApply) (bool, error) {
	db := service.GetPool()
	err := db.Table(ApplyDeployTab).Where("id=?", deploy.Id).UpdateColumns(deploy).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func BatchUpdateStatus(status common.DeployStatus, reason string, ids []uint) int64 {
	db := service.GetPool()
	db = db.Exec("update apply_deploy set status=?, reject_reason = ?, gmt_modified = now() where id in ?", status, reason, ids)
	return db.RowsAffected
}

func CloseDeploy(id uint64) (bool, error) {
	applyInfo, err := LoadById(id)
	if err != nil {
		return false, err
	}

	if applyInfo.IsApply() {
		DeleteDeployRecord(id)
		return true, nil
	}

	if applyInfo.IsApprove() {
		now := time.Now()
		deploy := model.DeployApply{
			Id:          uint(id),
			Status:      common.Cancel,
			GmtModified: &now,
		}

		return ModifyDeployInfo(&deploy)
	}

	return true, nil
}

func CountApplyDeployByUserId(userId uint64) (int, error) {
	db := service.GetPool()
	var count int64
	err := db.Table(ApplyDeployTab).Where("apply_id=? or operator_id=?", userId, userId).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func CronProcessApproveStatus() {
	log := logger.GetInstance()
	c := cron.New()
	spec := "0 30 0 * * ?"
	err := c.AddFunc(spec, func() {
		processApproveStatus()
	})
	if err != nil {
		log.Errorf("AddFunc error : %v", err)
		return
	}
	c.Start()
}

func processApproveStatus() {
	log := logger.GetInstance()
	ext := model.UserRoleExt{
		UserId:   0,
		RoleId:   1,
		RoleName: common.DefaultAdmin,
	}

	statusList := []common.DeployStatus{common.Approve}
	now := time.Now()
	oneYearBefore := now.AddDate(-1, 0, 0)
	sevenDayBefore := now.AddDate(0, 0, -7)
	paginate, err := SearchUserDeploys(ext, "", statusList, &oneYearBefore, &sevenDayBefore, 1, 2000)
	if err != nil {
		log.Error("cron process cause error:" + err.Error())
		return
	}

	if paginate.Total <= 0 {
		log.Info("get deploy record is empty")
		return
	}
	list := paginate.List
	array := list.([]model.DeployVO)
	ids := make([]uint, 0)
	for _, r := range array {
		id := r.Id
		ids = append(ids, id)
	}

	if len(ids) <= 0 {
		return
	}

	num := BatchUpdateStatus(common.Cancel, "系统自动关闭", ids)
	log.Info("batch cancel approve num:" + strconv.FormatInt(num, 10))
}

func DeployApp(resources, appName, imageVersion string, replicas int64, callback kubesphere.DeployCallback) (*kubesphere.ResourceInfo, error) {
	r, err := kubesphere.DeployApp(resources, appName, imageVersion, replicas, callback)
	if err != nil {
		return nil, err
	}

	appCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Namespace: "devops",
			Name:      "app_deploy_counter",
			ConstLabels: map[string]string{
				"appName": appName,
			},
		})
	counter, loaded := appDeployCounterMap.LoadOrStore(appName, appCounter)
	prometheusCounter := counter.(prometheus.Counter)
	if !loaded {
		prometheus.MustRegister(prometheusCounter)
	}
	prometheusCounter.Inc()
	if imageVersion == "" {
		return r, nil
	}

	app, err := appservice.GetAppByName(appName)
	chooseVersion := strings.Split(imageVersion, ":")[1]
	dImageVersion := sql.NullString{
		String: chooseVersion,
		Valid:  true,
	}

	now := time.Now()
	mApp := appservice.App{
		Id:          app.Id,
		ImgVersion:  dImageVersion,
		GmtModified: &now,
	}
	appservice.ModifyApp(&mApp)
	return r, err
}
