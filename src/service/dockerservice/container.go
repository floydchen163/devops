package dockerservice

import (
	"devops/src/common"
	"devops/src/service"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ContainerTable = "container"
)

func FetchContainers(id uint, containerName string) ([]ContainerVO, error) {
	db := service.GetPool()
	containerTable := db.Table(ContainerTable)
	whereClause := gorm.Expr("node_id=?", id)
	if containerName != "" {
		whereClause = gorm.Expr("? and container_name = ?", whereClause, containerName)
	}

	containerTable.Clauses(whereClause)
	var containers []Container
	err := containerTable.Find(&containers).Error
	if err != nil {
		return nil, err
	}

	size := len(containers)
	if size <= 0 {
		return []ContainerVO{}, nil
	}

	var result []ContainerVO
	for _, item := range containers {
		vo := ContainerVO{
			Id:             item.Id,
			NodeId:         item.NodeId,
			ContainerName:  item.ContainerName,
			ContainerId:    item.ContainerId,
			ContainerImage: item.ContainerImage,
			ImageVersion:   item.ImageVersion,
			Command:        item.Command,
			Status:         item.Status,
			StatusInfo:     item.StatusInfo,
			Ports:          item.Ports,
			Mount:          item.Mount,
			CreateTime:     item.CreateTime.Format(common.DefaultTimeFormat),
			GmtModified:    item.GmtModified.Format(common.DefaultTimeFormat),
		}
		result = append(result, vo)
	}

	return result, nil
}

func DeleteContainer(id string) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from "+ContainerTable+" where container_id=?", id).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func ExistContainers(nodeId uint) (bool, error) {
	db := service.GetPool()
	var num int64
	err := db.Table(ContainerTable).Where("node_id=?", nodeId).Count(&num).Error
	if err != nil {
		return false, err
	}
	return num > 0, nil
}

func FetchContainer(containerId string) (*Container, error) {
	db := service.GetPool()
	var containerInfo Container
	err := db.Table(ContainerTable).Where("container_id=?", containerId).Find(&containerInfo).Error
	if err != nil {
		return nil, err
	}

	return &containerInfo, nil
}

func FetchNodeContainers(nodeId uint) ([]Container, error) {
	db := service.GetPool()
	var containers []Container
	err := db.Table(ContainerTable).Where("node_id=?", nodeId).Find(&containers).Error
	if err != nil {
		return nil, err
	}

	return containers, nil
}

func BatchCreateContainers(dbContainers []Container) (bool, error) {
	db := service.GetPool()
	err := db.Table(ContainerTable).CreateInBatches(dbContainers, len(dbContainers)).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func UpdateContainers(dbContainers []Container) (bool, error) {
	db := service.GetPool().Table(ContainerTable)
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
		}),
	}).Create(&dbContainers).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func DeleteContainersByIds(containerIds []string) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from "+ContainerTable+" where container_id in ?", containerIds).Error
	if err != nil {
		return false, err
	}

	return true, nil
}
