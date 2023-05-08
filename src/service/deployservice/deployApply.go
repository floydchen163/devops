package deployservice

import (
	"devops/src/common"
	"devops/src/kubesphere"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
)

func SaveDeployApply(apply *model.DeployApply) (bool, error) {
	db := service.GetPool()
	if err := db.Table("apply_deploy").Create(apply).Error; err != nil {
		return false, err
	}
	return true, nil
}

func LoadDeployApplyByCondition(appName, imageVersion string, statusList []common.DeployStatus) (*model.DeployApply, error) {
	db := service.GetPool()
	deployApply := model.DeployApply{}
	err := db.Table("apply_deploy").Where("app_name = ? and image_version = ? and status in ?", appName, imageVersion, statusList).Find(&deployApply).Error
	if err != nil {
		return nil, err
	}

	return &deployApply, nil
}

func CountDeploys(userId uint, statusList []common.DeployStatus) (int64, error) {
	var count int64
	db := service.GetPool()
	if statusList == nil {
		db = db.Table("apply_deploy").Where("apply_id=?", userId)
	} else {
		db = db.Table("apply_deploy").Where("apply_id=? and status in ?", userId, statusList)
	}
	err := db.Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

func SearchUserDeploys(userId uint, appName string, statusList []common.DeployStatus, pageNo, pageSize int) (*common.Paginate, error) {
	log := logger.GetInstance()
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
	db := service.GetPool().Table("apply_deploy")
	if len(statusList) <= 0 && appName != "" {
		db = db.Where("apply_id=? and app_name=?", userId, appName)
	} else if len(statusList) <= 0 && appName == "" {
		db = db.Where("apply_id=?", userId)
	} else if len(statusList) > 0 && appName != "" {
		db = db.Where("apply_id=? and app_name=? and status in ?", userId, appName, statusList)
	} else if len(statusList) > 0 && appName == "" {
		db = db.Where("apply_id=? and status in ?", userId, statusList)
	}

	db.Scopes(service.PaginateHandler(&paginate)).Find(&deployList)

	var resultList []model.DeployVO
	if len(deployList) <= 0 {
		paginate.SetList(resultList)
		return &paginate, nil
	}

	localConfig := model.GetLocalConfigInstance()
	resourceInfos, err := kubesphere.GetResourceInfos(localConfig.Kubesphere.Namespace, common.DefaultDeployments, "", "", "1", "500", "updateTime")
	if err != nil {
		log.Error("fetch kubesphere info cause error:" + err.Error())
		paginate.SetList(resultList)
		return &paginate, nil
	}

	if len(resourceInfos.Items) <= 0 {
		log.Error("fetch kubesphere info is empty, please check:" + err.Error())
		paginate.SetList(resultList)
		return &paginate, nil
	}

	appMap := make(map[string]kubesphere.K8sDeployInfo)
	for _, item := range resourceInfos.Items {
		k8sDeploy := item.GetDeployInfo()
		appMap[k8sDeploy.AppName] = *k8sDeploy
	}

	for _, item := range deployList {
		deploy := model.DeployVO{
			Id:           item.Id,
			AppName:      item.AppName,
			ImageVersion: item.ImageVersion,
			Replicas:     item.Replicas,
			ApplyId:      item.ApplyId,
			Description:  item.Description,
			Status:       item.Status,
			OperationId:  item.OperationId,
			PublishTime:  item.PublishTime,
			GmtCreate:    item.GmtCreate,
			GmtModified:  item.GmtModified,
		}
		appName := item.AppName
		d, exists := appMap[appName]
		if exists {
			deploy.CurrentImageVersion = d.ImageVersion
			deploy.CurrentReplicas = d.Replicas
		}

		resultList = append(resultList, deploy)
	}

	paginate.SetList(resultList)
	return &paginate, nil
}
