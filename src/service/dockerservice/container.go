package dockerservice

import (
	"devops/src/common"
	"devops/src/dao/containerdao"
	"devops/src/dao/nodedao"
	"devops/src/service/dockerservice/dockerproxy"
	"devops/src/service/opssync"
	"sync"
)

func SearchContainers(nodeIds []uint, containerName string, isLike bool) ([]ContainerVO, error) {
	containers, err := containerdao.FetchContainers(nodeIds, containerName, isLike)
	if err != nil {
		return nil, err
	}

	size := len(containers)
	if size <= 0 {
		return []ContainerVO{}, nil
	}

	// 去重
	var nids = make(map[uint]byte)
	for _, e := range containers {
		_, ok := nids[e.NodeId]
		if ok {
			continue
		}
		nids[e.NodeId] = 0x1
	}

	var oneNodeIds []uint
	for k, _ := range nids {
		oneNodeIds = append(oneNodeIds, k)
	}

	nodeMap, err := nodedao.FetchNodeMapByIds(oneNodeIds)
	if err != nil {
		return nil, err
	}

	var result []ContainerVO
	imageAddress := common.GetWebConfigInstance().GetHarborAddress()
	for _, item := range containers {
		s := item.TargetStatus
		statusInfo := item.StatusInfo
		if s == 8 {
			statusInfo = "容器关闭中..."
		} else if s == 9 {
			statusInfo = "容器重启中..."
		}

		var ip = ""
		node, exist := nodeMap[item.NodeId]
		if exist {
			ip = node.Ip
		}

		vo := ContainerVO{
			Id:             item.Id,
			NodeId:         item.NodeId,
			ContainerName:  item.ContainerName,
			ContainerId:    item.ContainerId,
			ContainerImage: item.GetShortContainerImage(imageAddress + "/"),
			ImageVersion:   item.ImageVersion,
			Command:        item.Command,
			Status:         item.Status,
			StatusInfo:     statusInfo,
			Ports:          item.Ports,
			Mount:          item.Mount,
			Ip:             ip,
			CreateTime:     item.CreateTime.Format(common.DefaultTimeFormat),
			GmtModified:    item.GmtModified.Format(common.DefaultTimeFormat),
			IsLock:         item.IsRecordLock(),
		}
		result = append(result, vo)
	}

	return result, nil
}

func FetchDbNodeContainer(nodeId uint, appName string) (*containerdao.Container, error) {
	return containerdao.FetchNodeContainer(nodeId, appName)
}

func FetchNodeContainer(nodeId uint, appName string) (*containerdao.Container, error) {
	operator, err := dockerproxy.CreateOperatorByNodeId(nodeId)
	if err != nil {
		return nil, err
	}

	containers, err := operator.List(appName)
	if err != nil {
		return nil, err
	}

	if len(containers) <= 0 {
		return &containerdao.Container{}, nil
	}

	item := containers[0]
	result := opssync.ConvertDbContainer(nodeId, item)
	return &result, nil
}

func SyncAppContainers(appName string) (bool, error) {
	containers, err := containerdao.FetchContainers(nil, appName, false)
	if err != nil {
		return false, err
	}

	if len(containers) <= 0 {
		return false, nil
	}

	var nodeMap = make(map[uint]byte)
	// 去重
	for _, e := range containers {
		nodeId := e.NodeId
		_, exists := nodeMap[nodeId]
		if exists {
			continue
		}
		nodeMap[nodeId] = 0x1
	}

	var nodeIds []uint
	for k, _ := range nodeMap {
		nodeIds = append(nodeIds, k)
	}

	nodes, err := nodedao.FetchNodesByIds(nodeIds)

	var wg sync.WaitGroup
	wg.Add(len(nodes))
	for i, _ := range nodes {
		k := i
		go func() {
			defer wg.Done()
			nodeSync := opssync.GetSync(nodes[k])
			nodeSync.SyncContainers(false)
		}()
	}

	wg.Wait()
	return true, nil
}

func FetchContainersByName(name string) ([]containerdao.Container, error) {
	return containerdao.FetchContainersByName(name)
}
