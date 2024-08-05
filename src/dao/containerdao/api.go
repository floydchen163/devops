package containerdao

import (
	"devops/src/dao/commondao"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ContainerTable = "container"
)

func DeleteContainer(id string) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+ContainerTable+" where container_id=?", id).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func ExistContainers(nodeId uint) (bool, error) {
	db := commondao.GetPool()
	var num int64
	err := db.Table(ContainerTable).Where("node_id=?", nodeId).Count(&num).Error
	if err != nil {
		return false, err
	}
	return num > 0, nil
}

func DeleteContainersByNodeId(nodeId uint) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+ContainerTable+" where node_id=?", nodeId).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func FetchContainer(containerId string) (*Container, error) {
	db := commondao.GetPool()
	var containerInfo Container
	err := db.Table(ContainerTable).Where("container_id=?", containerId).Find(&containerInfo).Error
	if err != nil {
		return nil, err
	}

	return &containerInfo, nil
}

func FetchNodeContainers(nodeId uint) ([]Container, error) {
	db := commondao.GetPool()
	var containers []Container
	err := db.Table(ContainerTable).Where("node_id=?", nodeId).Find(&containers).Error
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func FetchContainersByName(name string) ([]Container, error) {
	db := commondao.GetPool()
	var containers []Container
	err := db.Table(ContainerTable).Where("container_name=?", name).Order("node_id asc").Find(&containers).Error
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func FetchNodeContainer(nodeId uint, appName string) (*Container, error) {
	db := commondao.GetPool()
	var container Container
	err := db.Table(ContainerTable).Where("node_id=? and container_name=?", nodeId, appName).Limit(1).Find(&container).Error
	if err != nil {
		return nil, err
	}

	return &container, nil
}

func BatchCreateContainers(dbContainers []Container) (bool, error) {
	db := commondao.GetPool()
	err := db.Table(ContainerTable).CreateInBatches(dbContainers, len(dbContainers)).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func UpdateContainers(dbContainers []Container) (bool, error) {
	db := commondao.GetPool().Table(ContainerTable)
	err := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"container_name",
			"container_image",
			"image_version",
			"status",
			"status_info",
			"ports",
			"mount",
			"command",
			"create_time",
			"gmt_modified",
			"target_status",
			"target_status_time",
		}),
	}).Create(&dbContainers).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func UpdateContainer(container Container, selects ...string) (bool, error) {
	db := commondao.GetPool().Table(ContainerTable)
	if selects != nil && len(selects) > 0 {
		db = db.Select(selects)
	}

	err := db.UpdateColumns(container).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func DeleteContainersByIds(containerIds []string) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+ContainerTable+" where container_id in ?", containerIds).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func FetchContainers(nodeIds []uint, containerName string, isLike bool) ([]Container, error) {
	db := commondao.GetPool()
	containerTable := db.Table(ContainerTable)
	whereClause := gorm.Expr("1=1")
	if nodeIds != nil && len(nodeIds) > 0 {
		whereClause = gorm.Expr("? and node_id in ?", whereClause, nodeIds)
	}

	if containerName != "" {
		if isLike {
			whereClause = gorm.Expr("? and container_name like ?", whereClause, containerName+"%")
		} else {
			whereClause = gorm.Expr("? and container_name = ?", whereClause, containerName)
		}
	}

	containerTable.Clauses(whereClause).Order("create_time desc")
	var containers []Container
	err := containerTable.Find(&containers).Error
	if err != nil {
		return nil, err
	}

	return containers, nil
}

func FetchContainersByCondition(names []string, status []int, selects ...string) ([]Container, error) {
	db := commondao.GetPool()
	tab := db.Table(ContainerTable)
	if len(selects) > 0 {
		tab = tab.Select(selects)
	}
	whereClause := gorm.Expr("1=1")
	if len(names) > 0 {
		whereClause = gorm.Expr("? and container_name in ?", whereClause, names)
	}

	if len(status) > 0 {
		whereClause = gorm.Expr("? and status in ?", whereClause, status)
	}

	tab.Clauses(whereClause)
	var containers []Container
	err := tab.Find(&containers).Error
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func FetchSimpleContainersByCondition(names []string, status []int) ([]Container, error) {
	return FetchContainersByCondition(names, status, "id", "node_id", "container_name", "container_id")
}
