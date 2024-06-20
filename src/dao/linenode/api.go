package linenode

import (
	"devops/src/dao/commondao"
	"devops/src/logger"
)

const LineNodeTab = "line_node"

var (
	log = logger.GetInstance()
)

func FetchNodeLineMap(nodeIds []uint) (map[uint][]uint, error) {
	lineNodes, err := FetchNodeLine(nodeIds)
	if err != nil {
		return nil, err
	}

	lineNodeMap := make(map[uint][]uint)
	if lineNodes == nil {
		return lineNodeMap, nil
	}

	for _, lineNode := range lineNodes {
		lineNodeMap[lineNode.NodeId] = append(lineNodeMap[lineNode.NodeId], lineNode.LineId)
	}
	return lineNodeMap, nil
}

func FetchNodeLine(nodeIds []uint) ([]LineNode, error) {
	var result []LineNode
	tab := commondao.GetPool().Table(LineNodeTab)

	records := tab.Where("node_id in ?", nodeIds).Find(&result)

	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}

	return result, nil
}

func Delete(nodeId uint64) (bool, error) {
	db := commondao.GetPool()
	db.Exec("delete from line_node where node_id = ?", nodeId)
	return true, nil
}

func DeleteByIds(ids []uint) (bool, error) {
	db := commondao.GetPool()
	db.Exec("delete from line_node where id in ?", ids)
	return true, nil
}

func ExistNodes(serviceLineId uint64) (bool, error) {
	db := commondao.GetPool().Table(LineNodeTab)
	var count int64
	db.Where("line_id = ?", serviceLineId).Count(&count)
	return count > 0, nil
}

func Create(node LineNode) (uint, error) {
	db := commondao.GetPool().Table(LineNodeTab)
	err := db.Create(&node).Error
	if err != nil {
		return 0, err
	}
	return node.Id, nil
}

func BatchCreate(lineNodes []LineNode) (bool, error) {
	db := commondao.GetPool().Table(LineNodeTab)
	err := db.CreateInBatches(lineNodes, len(lineNodes)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func FetchNodeIdsByLineId(lineId uint) ([]uint, error) {
	var result []uint
	tab := commondao.GetPool().Table(LineNodeTab)

	records := tab.Where("line_id = ?", lineId).Pluck("node_id", &result)

	if records.Error != nil {
		return nil, records.Error
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}

	return result, nil
}
