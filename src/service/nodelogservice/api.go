package nodelogservice

import (
	"devops/src/dao/nodelogdao"
)

func CreateNodeLog(nodeLog nodelogdao.NodeLog) (uint, error) {
	return nodelogdao.CreateNodeLog(nodeLog)
}

func ExistsNodeLog(nodeId uint) (bool, error) {
	return nodelogdao.ExistsNodeLog(nodeId)
}

func GetNodeLog(nodeId uint) (*nodelogdao.NodeLog, error) {
	return nodelogdao.GetNodeLog(nodeId)
}

func UpdateNodeLog(nodeLog nodelogdao.NodeLog, selects ...string) (bool, error) {
	return nodelogdao.UpdateNodeLog(nodeLog, selects...)
}

func GetLogs(nodeId uint) (string, error) {
	nodeLog, err := nodelogdao.GetNodeLog(nodeId)
	if err != nil {
		return "", err
	}
	return nodeLog.Log, nil
}
