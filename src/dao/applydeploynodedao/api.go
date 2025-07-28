package applydeploynodedao

import (
	"devops/src/dao/commondao"
	"time"
)

const ApplyDeployNodeTab = "apply_deploy_node_info"

func BatchAdd(applyInfos []ApplyDeployNode) (int64, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	records := db.CreateInBatches(applyInfos, len(applyInfos))
	err := records.Error
	if err != nil {
		return 0, err
	}
	return records.RowsAffected, nil
}

func FetchByApplyId(applyId uint64, selects ...string) ([]ApplyDeployNode, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	if len(selects) > 0 {
		db = db.Select(selects)
	}
	var applyInfos []ApplyDeployNode
	records := db.Where("apply_id = ?", applyId).Order("id asc").Find(&applyInfos)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected == 0 {
		return nil, nil
	}
	return applyInfos, nil
}

func LoadByApplyIdAndNodeId(applyId uint64, nodeId uint64) (*ApplyDeployNode, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	var applyNodeInfo ApplyDeployNode
	records := db.Where("apply_id = ? and node_id = ?", applyId, nodeId).Find(&applyNodeInfo)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}

	return &applyNodeInfo, nil
}

func SearchByAppNameAndTime(appName string, statusList []ApplyDeployStatus, startTime, endTime *time.Time, selects ...string) ([]ApplyDeployNode, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	if len(selects) > 0 {
		db = db.Select(selects)
	}
	var applyNodeInfos []ApplyDeployNode
	records := db.Where("app_name = ? and status in (?) and gmt_modified >= ? and gmt_modified <= ?", appName, statusList, startTime, endTime).Order("gmt_modified desc").Find(&applyNodeInfos)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return applyNodeInfos, nil
}

func LoadById(id uint64) (*ApplyDeployNode, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	var applyNodeInfo ApplyDeployNode
	records := db.Where("id = ?", id).Find(&applyNodeInfo)
	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}

	return &applyNodeInfo, nil
}

func Modify(applyNodeInfo *ApplyDeployNode, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(ApplyDeployNodeTab)
	records := db.Model(applyNodeInfo).Select(selects).Where("apply_id=? and node_id=?", applyNodeInfo.ApplyId, applyNodeInfo.NodeId).Updates(applyNodeInfo)
	if records.Error != nil {
		return false, records.Error
	}

	return records.RowsAffected > 0, nil
}
