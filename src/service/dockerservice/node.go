package dockerservice

import (
	"devops/src/common"
	"devops/src/service"
	"fmt"
)

const (
	NodeTable = "node"
)

func CreateNode(node Node) (uint, error) {
	db := service.GetPool().Table(NodeTable)
	err := db.Create(&node).Error
	if err != nil {
		return 0, err
	}
	return node.Id, nil
}

func FetchNodeByUrl(url string) (*Node, error) {
	db := service.GetPool().Table(NodeTable)
	db.Where("url=?", url)

	var dbNode Node
	err := db.Find(&dbNode).Error
	if err != nil {
		return nil, err
	}

	return &dbNode, nil
}

func FetchNode(id uint) (*Node, error) {
	db := service.GetPool()
	nodeTable := db.Table(NodeTable)
	nodeTable.Where("id=?", id)
	var dbNode Node
	err := nodeTable.Find(&dbNode).Error
	if err != nil {
		return nil, err
	}

	return &dbNode, nil
}

func ExistsNode(id uint64) (bool, error) {
	var count int64
	db := service.GetPool()
	err := db.Table(NodeTable).Where("id=?", id).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func DeleteNode(id uint64) (bool, error) {
	exist, err := ExistContainers(uint(id))
	if err != nil {
		return false, err
	}
	if exist {
		return false, common.OpsError("该节点存在容器，请先删除容器！")
	}
	db := service.GetPool()
	db.Exec("delete from node where id = ?", id)
	return true, nil
}

func UpdateNode(node Node, selects ...string) (bool, error) {
	db := service.GetPool().Table(NodeTable)
	if selects != nil && len(selects) > 0 {
		db = db.Select(selects)
	}

	err := db.UpdateColumns(node).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	db := service.GetPool().Table(NodeTable)
	if name != "" {
		db = db.Where("node_name like ?", name+"%")
	}

	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return nil, err
	}

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var nodeList []Node
	db.Order("id desc")
	err = db.Scopes(service.PaginateHandler(&paginate)).Find(&nodeList).Error
	if err != nil {
		return nil, err
	}

	var nodeVOList []NodeVO
	if len(nodeList) <= 0 {
		paginate.SetList([]NodeVO{})
		return &paginate, nil
	}

	for _, item := range nodeList {
		statusStr := ""
		if item.Status >= 0 {
			statusStr = "Online"
		} else {
			statusStr = "Offline"
		}
		nodeVo := NodeVO{
			Id:               item.Id,
			NodeName:         item.NodeName,
			Ip:               item.Ip,
			Url:              item.Url,
			Status:           item.Status,
			ContainerRunning: item.ContainerRunning,
			ContainerPaused:  item.ContainerPaused,
			ContainerStop:    item.ContainerStop,
			Images:           item.Images,
			KernelVersion:    item.KernelVersion,
			Cpus:             item.Cpus,
			MemoryTotal:      item.MemoryTotal,
			ServerVersion:    item.ServerVersion,
			GmtModifiedStr:   item.GmtModified.Format(common.DefaultTimeFormat),
			StatusStr:        statusStr,
		}

		nodeVOList = append(nodeVOList, nodeVo)
	}

	paginate.SetList(nodeVOList)
	return &paginate, nil
}

func FetchAllNodes() ([]Node, error) {
	db := service.GetPool().Table(NodeTable)
	var nodeList []Node
	err := db.Find(&nodeList).Error
	if err != nil {
		log.Error(fmt.Sprintf("fetch all node cause error:%v", err))
		return nil, err
	}

	return nodeList, nil
}
