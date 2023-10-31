package dockerservice

import (
	"context"
	"devops/src/common"
	"devops/src/logger"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"go.uber.org/zap/buffer"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	Enter = "\n"
)

var (
	log       = logger.GetInstance()
	StatusMap = map[string]int{
		"created":    1,
		"restarting": 2,
		"running":    3,
		"removing":   4,
		"paused":     5,
		"exited":     6,
		"dead":       7,
	}
)

func Add(url string) (uint, error) {
	dbNode, err := FetchNodeByUrl(url)
	if *dbNode != (Node{}) {
		return 0, common.OpsError("当前Node已经存在！")
	}

	ctx := context.Background()
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	if err != nil {
		return 0, common.OpsError(err.Error())
	}
	info, err := cli.Info(ctx)
	if err != nil {
		return 0, common.OpsError(err.Error())
	}

	shortUrl := url
	shortUrl = strings.ReplaceAll(shortUrl, "https://", "")
	shortUrl = strings.ReplaceAll(shortUrl, "http://", "")
	idx := strings.Index(shortUrl, ":")
	ip := ""
	if idx == -1 {
		idx = strings.Index(shortUrl, "/")
		if idx == -1 {
			ip = shortUrl
		} else {
			ip = shortUrl[:idx]
		}
	} else {
		ip = shortUrl[:idx]
	}

	now := time.Now()
	node := Node{
		Url:              url,
		NodeName:         info.Name,
		Ip:               ip,
		ContainerRunning: info.ContainersRunning,
		ContainerPaused:  info.ContainersPaused,
		ContainerStop:    info.ContainersStopped,
		ServerVersion:    info.ServerVersion,
		KernelVersion:    info.KernelVersion,
		Images:           info.Images,
		Cpus:             info.NCPU,
		MemoryTotal:      info.MemTotal,
		Status:           0,
		GmtCreate:        &now,
		GmtModified:      &now,
	}

	num, err := CreateNode(node)
	if err != nil {
		return 0, err
	}
	return num, nil
}

func Update(id uint) (bool, error) {
	dbNode, err := FetchNode(id)
	if *dbNode == (Node{}) {
		return true, nil
	}

	url := dbNode.Url
	now := time.Now()
	var node Node
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	if err != nil {
		node = Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		UpdateNode(node)
		return false, err
	}

	ctx := context.Background()
	info, err := cli.Info(ctx)
	if err != nil {
		node = Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		UpdateNode(node)
		return false, err
	}

	node = Node{
		Id:               id,
		NodeName:         info.Name,
		ContainerRunning: info.ContainersRunning,
		ContainerPaused:  info.ContainersPaused,
		ContainerStop:    info.ContainersStopped,
		ServerVersion:    info.ServerVersion,
		KernelVersion:    info.KernelVersion,
		Images:           info.Images,
		Cpus:             info.NCPU,
		MemoryTotal:      info.MemTotal,
		Status:           0,
		GmtModified:      &now,
	}

	// 解决默认值不更新的问题，指定更新字段
	_, err = UpdateNode(node, "node_name",
		"container_running",
		"container_stop",
		"server_version",
		"kernel_version",
		"images",
		"cpus",
		"memory_total",
		"status",
		"gmt_modified")
	if err != nil {
		return false, err
	}
	return true, nil
}

func SyncInfo() {
	timeTicker := common.TimeTicker{
		Ticker: time.NewTicker(time.Minute),
		Runner: doSyncApp,
	}
	go func() {
		timeTicker.Start()
	}()
}

func doSyncApp() error {
	nodeList, err := FetchAllNodes()
	if err != nil {
		return err
	}

	size := len(nodeList)
	if size <= 0 {
		log.Info("node list is empty, skip")
		return nil
	}

	var wg sync.WaitGroup
	wg.Add(size)
	for _, item := range nodeList {
		id := item.Id
		go func() {
			defer wg.Done()
			success, err := Update(id)
			if err != nil {
				log.Error(fmt.Sprintf("update node info cause error:%v", err))
				return
			}

			if success {
				success, err = SyncContainerList(id)
				if err != nil {
					log.Error(fmt.Sprintf("sync container info cause error:%v", err))
				}
			}
		}()
	}

	wg.Wait()
	return nil
}

func SyncContainerList(id uint) (bool, error) {
	dbNode, err := FetchNode(id)
	if err != nil {
		return false, err
	}

	if *dbNode == (Node{}) {
		return true, nil
	}

	// 离线跳过
	if !dbNode.IsOnline() {
		return true, nil
	}

	dbContainers, err := FetchNodeContainers(dbNode.Id)
	if err != nil {
		return false, err
	}

	var containerMap = make(map[string]Container, 0)
	for i, item := range dbContainers {
		containerMap[item.ContainerId] = dbContainers[i]
	}

	url := dbNode.Url
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()
	options := types.ContainerListOptions{
		All: true,
	}
	containers, err := cli.ContainerList(ctx, options)
	if err != nil {
		return false, err
	}

	var addList []Container
	var delContainerIdList []string
	var updateList []Container
	var containerIds []string
	for _, item := range containers {
		c := ConvertDbContainer(id, item)
		containerId := item.ID
		dbObj, exists := containerMap[containerId]
		if exists {
			c.Id = dbObj.Id
			targetStatusTime := dbObj.TargetStatusTime
			targetStatus := dbObj.TargetStatus
			// 本地运行点关闭，远程已经关闭
			if targetStatus != 0 && targetStatus == 8 && c.Status == 6 {
				c.TargetStatus = 0
				c.TargetStatusTime = nil
			} else {
				if targetStatusTime != nil {
					if time.Now().Sub(*targetStatusTime) > 10*time.Minute {
						c.TargetStatus = 0
						c.TargetStatusTime = nil
					} else {
						c.TargetStatus = targetStatus
						c.TargetStatusTime = targetStatusTime
					}
				} else {
					c.TargetStatus = targetStatus
					c.TargetStatusTime = targetStatusTime
				}

			}
			updateList = append(updateList, c)
			containerIds = append(containerIds, containerId)
		} else {
			addList = append(addList, c)
		}
	}

	for _, item := range containerIds {
		delete(containerMap, item)
	}

	for k, _ := range containerMap {
		delContainerIdList = append(delContainerIdList, k)
	}

	if len(addList) > 0 {
		_, err := BatchCreateContainers(addList)
		if err != nil {
			log.Error(fmt.Sprintf("batch create container cause error:%v", err))
		}
	}

	if len(updateList) > 0 {
		_, err := UpdateContainers(updateList)
		if err != nil {
			log.Error(fmt.Sprintf("batch update container cause error:%v", err))
		}
	}

	if len(delContainerIdList) > 0 {
		_, err := DeleteContainersByIds(delContainerIdList)
		if err != nil {
			log.Error(fmt.Sprintf("batch delete container cause error:%v", err))
		}
	}
	return true, nil
}

func ConvertDbContainer(id uint, item types.Container) Container {
	image := item.Image
	version := "lastest"
	img := ""
	idx := strings.Index(image, ":")
	if idx != -1 {
		version = image[idx+1:]
		img = image[:idx]
	} else {
		img = image
	}

	ports := ""
	mount := ""
	portList := item.Ports
	size := len(portList)
	if size > 0 {
		for i := 0; i < size; i++ {
			e := portList[i]
			ports = ports + e.IP + ":" +
				strconv.FormatUint(uint64(e.PublicPort), 10) +
				"->" +
				strconv.FormatUint(uint64(e.PrivatePort), 10) + "/tcp"
			if i < size-1 {
				ports = ports + Enter
			}
		}
	}

	mountList := item.Mounts
	size = len(mountList)
	if size > 0 {
		for i := 0; i < size; i++ {
			e := mountList[i]
			mount = mount + e.Source +
				"->" +
				e.Destination
			if i < size-1 {
				mount = mount + Enter
			}
		}
	}

	status, exists := StatusMap[item.State]
	if !exists {
		status = 0
	}

	createTime := time.Unix(item.Created, 0)
	now := time.Now()

	c := Container{
		NodeId:         id,
		ContainerId:    item.ID,
		ContainerName:  item.Names[0][1:],
		ContainerImage: img,
		ImageVersion:   version,
		StatusInfo:     item.Status,
		Command:        item.Command,
		CreateTime:     &createTime,
		Ports:          ports,
		Mount:          mount,
		Status:         status,
		GmtCreate:      &now,
		GmtModified:    &now,
	}
	return c
}

func StartContainer(id string) (bool, error) {
	container, err := FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*container == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := container.NodeId
	node, err := FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()

	err = cli.ContainerStart(ctx, id, types.ContainerStartOptions{})
	if err != nil {
		return false, err
	}

	return true, nil
}

func StopContainer(id string) (bool, error) {
	containerInfo, err := FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	now := time.Now()
	updateObj := Container{
		Id:               containerInfo.Id,
		TargetStatus:     8,
		TargetStatusTime: &now,
	}

	_, err = UpdateContainer(updateObj)
	if err != nil {
		return false, err
	}

	// 优雅下线等待时间
	go func() {
		httpClient := common.GetHttpClientInstance()
		cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
		if err != nil {
			log.Error(fmt.Sprintf("create client:[%s] cause error:%v", id, err))
			return
		}
		defer cli.Close()
		ctx := context.Background()
		timeout := 60
		err = cli.ContainerStop(ctx, id, container.StopOptions{
			Timeout: &timeout,
		})

		if err != nil {
			log.Error(fmt.Sprintf("stop container:[%s] cause error:%v", id, err))
		}
	}()

	return true, nil
}

func GetContainerLog(id string) (string, error) {
	containerInfo, err := FetchContainer(id)
	if err != nil {
		return "", err
	}

	if (*containerInfo == Container{}) {
		return "", common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := containerInfo.NodeId
	node, err := FetchNode(nodeId)
	if err != nil {
		return "", err
	}

	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()
	reader, err := cli.ContainerLogs(ctx, id, types.ContainerLogsOptions{ShowStdout: true, Tail: "1000"})

	var writer io.Writer = new(buffer.Buffer)
	stdcopy.StdCopy(writer, writer, reader)

	buff, _ := writer.(*buffer.Buffer)
	return buff.String(), nil
}

func RemoveContainer(id string) (bool, error) {
	containerInfo, err := FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()

	err = cli.ContainerRemove(ctx, id, types.ContainerRemoveOptions{})
	if err != nil {
		return false, err
	}

	_, err = DeleteContainer(id)
	if err != nil {
		return false, err
	}
	return true, nil
}

func RestartContainer(id string) (bool, error) {
	containerInfo, err := FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	now := time.Now()
	updateObj := Container{
		Id:               containerInfo.Id,
		TargetStatus:     9,
		TargetStatusTime: &now,
	}

	_, err = UpdateContainer(updateObj)
	if err != nil {
		return false, err
	}

	go func() {
		httpClient := common.GetHttpClientInstance()
		cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
		if err != nil {
			log.Error(fmt.Sprintf("create client:[%s] cause error:%v", id, err))
		}
		defer cli.Close()
		ctx := context.Background()
		timeout := 60
		err = cli.ContainerRestart(ctx, id, container.StopOptions{
			Timeout: &timeout,
		})

		if err != nil {
			log.Error(fmt.Sprintf("restart container:[%s] cause error:%v", id, err))
		}

		updateObj := Container{
			Id:               containerInfo.Id,
			TargetStatus:     0,
			TargetStatusTime: nil,
			Status:           3,
			GmtModified:      &now,
		}
		_, err = UpdateContainer(updateObj, "target_status", "target_status_time", "status", "gmt_modified")
		if err != nil {
			log.Error(fmt.Sprintf("update container:[%s] cause error:%v", id, err))
		}
	}()

	return true, nil
}
