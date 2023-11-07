package dockerservice

import (
	"devops/src/common"
	"devops/src/dao/containerdao"
)

func FetchContainers(id uint, containerName string) ([]ContainerVO, error) {
	containers, err := containerdao.FetchContainers(id, containerName)
	if err != nil {
		return nil, err
	}

	size := len(containers)
	if size <= 0 {
		return []ContainerVO{}, nil
	}

	var result []ContainerVO
	for _, item := range containers {
		s := item.TargetStatus
		statusInfo := item.StatusInfo
		if s == 8 {
			statusInfo = "容器关闭中..."
		} else if s == 9 {
			statusInfo = "容器重启中..."
		}

		vo := ContainerVO{
			Id:             item.Id,
			NodeId:         item.NodeId,
			ContainerName:  item.ContainerName,
			ContainerId:    item.ContainerId,
			ContainerImage: item.ContainerImage,
			ImageVersion:   item.ImageVersion,
			Command:        item.Command,
			Status:         item.Status,
			StatusInfo:     statusInfo,
			Ports:          item.Ports,
			Mount:          item.Mount,
			CreateTime:     item.CreateTime.Format(common.DefaultTimeFormat),
			GmtModified:    item.GmtModified.Format(common.DefaultTimeFormat),
			IsLock:         item.IsRecordLock(),
		}
		result = append(result, vo)
	}

	return result, nil
}

func FetchNodeContainer(nodeId uint, appName string) (*containerdao.Container, error) {
	return containerdao.FetchNodeContainer(nodeId, appName)
}
