package nodelogdao

import (
	"devops/src/dao/commondao"
)

const (
	NodeLogTable = "node_log"
)

func CreateNodeLog(nodeLog NodeLog) (uint, error) {
	db := commondao.GetPool().Table(NodeLogTable)
	err := db.Create(&nodeLog).Error
	if err != nil {
		return 0, err
	}
	return nodeLog.Id, nil
}

func ExistsNodeLog(nodeId uint) (bool, error) {
	var count int64
	db := commondao.GetPool()
	err := db.Table(NodeLogTable).Where("node_id=?", nodeId).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func GetNodeLog(nodeId uint) (*NodeLog, error) {
	db := commondao.GetPool()
	var nodeLog NodeLog
	err := db.Table(NodeLogTable).Where("node_id=?", nodeId).Limit(1).Find(&nodeLog).Error
	if err != nil {
		return nil, err
	}

	return &nodeLog, nil
}

func UpdateNodeLog(nodeLog NodeLog, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(NodeLogTable)
	if selects != nil && len(selects) > 0 {
		db = db.Select(selects)
	}

	err := db.UpdateColumns(nodeLog).Error
	if err != nil {
		return false, err
	}

	return true, nil
}
