package dockerservice

import (
	"context"
	"devops/src/common"
	"devops/src/logger"
	"devops/src/service"
	"fmt"
	"github.com/docker/docker/client"
	"strings"
	"sync"
	"time"
)

const (
	NodeTable = "node"
)

var (
	log = logger.GetInstance()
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
				// TODO 同步当前机器的所有容器
			}
		}()
	}

	wg.Wait()
	return nil
}
