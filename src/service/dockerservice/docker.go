package dockerservice

import (
	"context"
	"devops/src/common"
	"devops/src/logger"
	"devops/src/service"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"go.uber.org/zap/buffer"
	"gorm.io/gorm"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	NodeTable      = "node"
	ContainerTable = "container"
	Enter          = "\n"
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

// 根据id判断节点是否存在
func ExistsNode(id uint64) (bool, error) {
	var count int64
	db := service.GetPool()
	err := db.Table(NodeTable).Where("id=?", id).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func Delete(id uint64) (bool, error) {
	db := service.GetPool()
	db.Exec("delete from node where id = ?", id)
	return true, nil
}

func Add(url string) (uint, error) {
	db := service.GetPool().Table(NodeTable)
	db.Where("url=?", url)

	var dbNode Node
	err := db.Find(&dbNode).Error
	if err != nil {
		return 0, err
	}

	if dbNode != (Node{}) {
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

	db.Create(&node)
	return node.Id, nil
}

func Update(id uint) (bool, error) {
	db := service.GetPool().Table(NodeTable)
	db.Where("id=?", id)
	var dbNode Node
	err := db.Find(&dbNode).Error
	if err != nil {
		return false, err
	}

	if dbNode == (Node{}) {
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

		db.Where("id=?", id).UpdateColumns(node)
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

		db.Where("id=?", id).UpdateColumns(node)
		return false, err
	}

	node = Node{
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
	err = db.Select(
		"node_name",
		"container_running",
		"container_stop",
		"server_version",
		"kernel_version",
		"images",
		"cpus",
		"memory_total",
		"status",
		"gmt_modified").UpdateColumns(node).Error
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

func SyncInfo() {
	timeTicker := common.TimeTicker{
		Ticker: time.NewTicker(30 * time.Second),
		Runner: doSyncApp,
	}
	go func() {
		timeTicker.Start()
	}()
}

func doSyncApp() error {
	db := service.GetPool().Table(NodeTable)
	var nodeList []Node
	err := db.Find(&nodeList).Error
	if err != nil {
		log.Error(fmt.Sprintf("fetch all node cause error:%v", err))
		return err
	}

	size := len(nodeList)
	if size <= 0 {
		log.Info("node list is empty, skip")
		return err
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
	db := service.GetPool()
	nodeTable := db.Table(NodeTable)
	nodeTable.Where("id=?", id)
	var dbNode Node
	err := nodeTable.Find(&dbNode).Error
	if err != nil {
		return false, err
	}

	if dbNode == (Node{}) {
		return true, nil
	}

	// 离线跳过
	if !dbNode.IsOnline() {
		return true, nil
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

	if len(containers) <= 0 {
		return true, nil
	}

	var dbContainers []Container
	for _, item := range containers {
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

		dbContainers = append(dbContainers, c)
	}

	sql := fmt.Sprintf("delete from %s where %s=%s", ContainerTable, "node_id", "?")
	err = db.Exec(sql, id).Error
	if err != nil {
		return false, err
	}

	recover()
	err = db.Table(ContainerTable).CreateInBatches(dbContainers, len(dbContainers)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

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

func FetchNodeById(id uint) (*Node, error) {
	db := service.GetPool()
	nodeTable := db.Table(NodeTable).Where("id=?", id)
	var node Node
	err := nodeTable.Find(&node).Error
	if err != nil {
		return nil, err
	}
	return &node, nil
}

func StartContainer(id string) (bool, error) {
	db := service.GetPool()
	var container Container
	err := db.Table(ContainerTable).Where("container_id=?", id).Find(&container).Error
	if err != nil {
		return false, err
	}

	if (container == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := container.NodeId
	node, err := FetchNodeById(nodeId)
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
	db := service.GetPool()
	var containerInfo Container
	err := db.Table(ContainerTable).Where("container_id=?", id).Find(&containerInfo).Error
	if err != nil {
		return false, err
	}

	if (containerInfo == Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := containerInfo.NodeId
	node, err := FetchNodeById(nodeId)
	if err != nil {
		return false, err
	}

	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()

	err = cli.ContainerStop(ctx, id, container.StopOptions{})
	if err != nil {
		return false, err
	}

	statusCh, errCh := cli.ContainerWait(ctx, id, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		if err != nil {
			return false, err
		}
	case s := <-statusCh:
		log.Info(fmt.Sprintf("with wait err:%v---with code:%d", s.Error, s.StatusCode))
	}

	return true, nil
}

func GetContainerLog(id string) (string, error) {
	db := service.GetPool()
	var containerInfo Container
	err := db.Table(ContainerTable).Where("container_id=?", id).Find(&containerInfo).Error
	if err != nil {
		return "", err
	}

	if (containerInfo == Container{}) {
		return "", common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := containerInfo.NodeId
	node, err := FetchNodeById(nodeId)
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
