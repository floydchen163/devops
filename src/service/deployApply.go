package service

import (
	"devops/src/common"
	"devops/src/model"
)

func SaveDeployApply(apply *model.DeployApply) (bool, error) {
	db := GetPool()
	if err := db.Table("apply_deploy").Create(apply).Error; err != nil {
		return false, err
	}
	return true, nil
}

func LoadDeployApplyByCondition(appName, imageVersion string, status common.DeployStatus) (*model.DeployApply, error) {
	db := GetPool()
	deployApply := model.DeployApply{}
	if err := db.Table("apply_deploy").Where("app_name = ? and image_version = ? and status = ?", appName, imageVersion, status).Find(&deployApply).Error; err != nil {
		return nil, err
	}

	if deployApply == (model.DeployApply{}) {
		return nil, nil
	}

	return &deployApply, nil
}
