package deployservice

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/userservice"
	"gorm.io/gorm"
	"time"
)

const ApplyDeployTab = "apply_deploy"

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

func CountDeploys(userId uint, statusList []common.DeployStatus) (int64, error) {
	var count int64
	db := service.GetPool()
	if statusList == nil {
		db = db.Table(ApplyDeployTab).Where("apply_id=?", userId)
	} else {
		db = db.Table(ApplyDeployTab).Where("apply_id=? and status in ?", userId, statusList)
	}
	err := db.Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func SearchUserDeploys(userId uint, appName string, statusList []common.DeployStatus, pageNo, pageSize int) (*common.Paginate, error) {
	count, err := CountDeploys(userId, statusList)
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

	if appName != "" {
		whereClause = gorm.Expr("? and app_name = ?")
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
		userIds = append(userIds, item.ApplyId)
	}

	users, err := userservice.GetUserList(userIds)
	userMap := make(map[uint]model.User)
	if err == nil {
		for _, item := range users {
			userMap[item.Id] = item
		}
	}

	for _, item := range deployList {
		user, exist := userMap[item.ApplyId]
		var showName = ""
		if exist {
			showName = user.GetNickName()
		}
		deploy := model.DeployVO{
			Id:                  item.Id,
			AppName:             item.AppName,
			ImageVersion:        item.ImageVersion,
			Replicas:            item.Replicas,
			ApplyId:             item.ApplyId,
			Description:         item.Description,
			Status:              item.Status,
			StatusShow:          common.GetDeployStatusShow(item.Status),
			OperationId:         item.OperationId,
			PublishTime:         item.PublishTime,
			GmtCreate:           item.GmtCreate,
			GmtModified:         item.GmtModified,
			CurrentReplicas:     item.FromReplicas,
			CurrentImageVersion: item.FromImageVersion,
			LastModified:        item.GmtModified.Format(common.DefaultTimeFormat),
			ApplyName:           showName,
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
