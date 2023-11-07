package dockerservice

import (
	"bufio"
	"context"
	"devops/src/common"
	"devops/src/dao/containerdao"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"devops/src/service/appservice"
	"devops/src/service/nacosservice"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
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

	restartPolicyMap = map[string]container.RestartPolicy{
		"always": container.RestartPolicy{
			Name:              "always",
			MaximumRetryCount: 0,
		},
	}
)

func DeleteNode(id uint64) (bool, error) {
	exist, err := containerdao.ExistContainers(uint(id))
	if err != nil {
		return false, err
	}
	if exist {
		return false, common.OpsError("该节点存在容器，请先删除容器！")
	}
	return nodedao.DeleteNode(id)
}

func Add(url string) (uint, error) {
	dbNode, err := nodedao.FetchNodeByUrl(url)
	if *dbNode != (nodedao.Node{}) {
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
	node := nodedao.Node{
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

	num, err := nodedao.CreateNode(node)
	if err != nil {
		return 0, err
	}
	return num, nil
}

func Update(id uint) (bool, error) {
	dbNode, err := nodedao.FetchNode(id)
	if *dbNode == (nodedao.Node{}) {
		return true, nil
	}

	url := dbNode.Url
	now := time.Now()
	var node nodedao.Node
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	if err != nil {
		node = nodedao.Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		nodedao.UpdateNode(node)
		return false, err
	}

	ctx := context.Background()
	info, err := cli.Info(ctx)
	if err != nil {
		node = nodedao.Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		nodedao.UpdateNode(node)
		return false, err
	}

	node = nodedao.Node{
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
	_, err = nodedao.UpdateNode(node, "node_name",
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
	nodeList, err := nodedao.FetchAllNodes()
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
	dbNode, err := nodedao.FetchNode(id)
	if err != nil {
		return false, err
	}

	if *dbNode == (nodedao.Node{}) {
		return true, nil
	}

	// 离线跳过
	if !dbNode.IsOnline() {
		return true, nil
	}

	dbContainers, err := containerdao.FetchNodeContainers(dbNode.Id)
	if err != nil {
		return false, err
	}

	var containerMap = make(map[string]containerdao.Container, 0)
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

	var addList []containerdao.Container
	var delContainerIdList []string
	var updateList []containerdao.Container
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
		_, err := containerdao.BatchCreateContainers(addList)
		if err != nil {
			log.Error(fmt.Sprintf("batch create container cause error:%v", err))
		}
	}

	if len(updateList) > 0 {
		_, err := containerdao.UpdateContainers(updateList)
		if err != nil {
			log.Error(fmt.Sprintf("batch update container cause error:%v", err))
		}
	}

	if len(delContainerIdList) > 0 {
		_, err := containerdao.DeleteContainersByIds(delContainerIdList)
		if err != nil {
			log.Error(fmt.Sprintf("batch delete container cause error:%v", err))
		}
	}
	return true, nil
}

func ConvertDbContainer(id uint, item types.Container) containerdao.Container {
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

	c := containerdao.Container{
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
	container, err := containerdao.FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*container == containerdao.Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := container.NodeId
	node, err := nodedao.FetchNode(nodeId)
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
	containerInfo, err := containerdao.FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == containerdao.Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	now := time.Now()
	updateObj := containerdao.Container{
		Id:               containerInfo.Id,
		TargetStatus:     8,
		TargetStatusTime: &now,
	}

	_, err = containerdao.UpdateContainer(updateObj)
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
	containerInfo, err := containerdao.FetchContainer(id)
	if err != nil {
		return "", err
	}

	if (*containerInfo == containerdao.Container{}) {
		return "", common.OpsError("当前容器不存在，请刷新！")
	}

	nodeId := containerInfo.NodeId
	node, err := nodedao.FetchNode(nodeId)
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
	containerInfo, err := containerdao.FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == containerdao.Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := nodedao.FetchNode(nodeId)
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

	_, err = containerdao.DeleteContainer(id)
	if err != nil {
		return false, err
	}
	return true, nil
}

func RestartContainer(id string) (bool, error) {
	containerInfo, err := containerdao.FetchContainer(id)
	if err != nil {
		return false, err
	}

	if (*containerInfo == containerdao.Container{}) {
		return false, common.OpsError("当前容器不存在，请刷新！")
	}
	nodeId := containerInfo.NodeId
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		return false, err
	}

	now := time.Now()
	updateObj := containerdao.Container{
		Id:               containerInfo.Id,
		TargetStatus:     9,
		TargetStatusTime: &now,
	}

	_, err = containerdao.UpdateContainer(updateObj)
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

		updateObj := containerdao.Container{
			Id:               containerInfo.Id,
			TargetStatus:     0,
			TargetStatusTime: nil,
			Status:           3,
			GmtModified:      &now,
		}
		_, err = containerdao.UpdateContainer(updateObj, "target_status", "target_status_time", "status", "gmt_modified")
		if err != nil {
			log.Error(fmt.Sprintf("update container:[%s] cause error:%v", id, err))
		}
	}()

	return true, nil
}

// docker发布
func Deploy(nodeId, appId uint, version string, seq int) (bool, <-chan string) {
	ch := make(chan string, 5000)
	defer close(ch)
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		ch <- fmt.Sprintf("%s 获取节点[%s]信息出现错误:%v", time.Now().Format(common.DefaultMillTimeFormat), nodeId, err)
		return false, ch
	}

	nodeLog := NodeLog{
		Ip: node.Ip,
	}

	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("获取应用[%s]出现错误%v", appId, err))
		return false, ch
	}
	appTemplate, err := appservice.GetAppTemplateVO(appId)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("获取应用[%s]出现错误%v", appId, err))
		return false, ch
	}

	appName := appTemplate.AppName
	ch <- nodeLog.getLog(fmt.Sprintf("开始部署容器[%s]", appName))
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(node.Url, common.DockerApiVersion, httpClient, map[string]string{})
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("创建docker client[%s]出现错误:%v", appTemplate.AppName, err))
		return false, ch
	}
	defer cli.Close()
	ctx := context.Background()
	harborAddress := common.GetWebConfigInstance().GetHarborAddress()
	imageUrl := fmt.Sprintf("%s/%s:%s", harborAddress, appTemplate.Image, version)

	ch <- nodeLog.getLog(fmt.Sprintf("拉取应用镜像[%s]...", imageUrl))
	reader, err := cli.ImagePull(ctx, imageUrl, types.ImagePullOptions{})
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("拉取镜像[%s]信息出现错误:%v", imageUrl, err))
		return false, ch
	}

	defer reader.Close()

	br := bufio.NewReader(reader)
	for {
		line, _, err := br.ReadLine()
		if err != nil {
			break
		}

		var imagePullProgress ImagePullProgress
		err = json.Unmarshal(line, &imagePullProgress)
		if err == nil {
			s := imagePullProgress.Status
			if strings.ToLower(s) == "downloading" || strings.ToLower(s) == "extracting" {
				ch <- nodeLog.getLog(fmt.Sprintf("%s %s", s, imagePullProgress.Progress))
			}
		}
	}

	ch <- nodeLog.getLog(fmt.Sprintf("进行应用[%s]查询...", appName))
	listOption := types.ContainerListOptions{
		All: true,
		Filters: filters.NewArgs(filters.KeyValuePair{
			Key:   "name",
			Value: appTemplate.AppName,
		}),
	}
	cn, err := cli.ContainerList(ctx, listOption)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("检查容器[%s]出现错误%v", appName, err))
		return false, ch
	}

	// 容器存在
	if cn != nil && len(cn) > 0 {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]已存在, 进行容器删除...", appName))

		cid := cn[0].ID
		status, exists := StatusMap[cn[0].State]
		if !exists {
			status = 0
		}

		if status == 3 {
			// nacos下线
			serverName := appTemplate.ServiceName
			if serverName != "" {
				ch <- nodeLog.getLog(fmt.Sprintf("进行[%s]nacos服务下线...", serverName))
				_, err = nacosservice.DownService(serverName, node.Ip)
				if err != nil {
					ch <- nodeLog.getLog(fmt.Sprintf("[%s]nacos服务下线失败:%v", serverName, err))
					// 继续
				}
			}

			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]进行停止操作...", appName, cn[0].Image))
			err = cli.ContainerStop(ctx, cid, container.StopOptions{})
			if err != nil {
				ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]停止失败%v...", appName, cn[0].Image, err))
				return false, ch
			}
		}

		err = cli.ContainerRemove(ctx, cid, types.ContainerRemoveOptions{})
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]去除容器失败%v...", appName, err))
			return false, ch
		}
	} else {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]不存在, 容器删除跳过...", appTemplate.AppName))
	}

	config := container.Config{}
	config.Image = imageUrl
	config.StopTimeout = appTemplate.StopWait

	hostConfig := container.HostConfig{}
	hostConfig.NetworkMode = container.NetworkMode(appTemplate.NetworkMode)

	rp := appTemplate.RestartPolicy
	restartPolicy, exists := restartPolicyMap[rp]
	if exists {
		hostConfig.RestartPolicy = restartPolicy
	}

	// port
	ports := appTemplate.Ports
	if !appTemplate.IsHost() {
		if ports != nil && len(ports) > 0 {
			exportPorts := make(nat.PortSet)
			portBinds := make(nat.PortMap)
			for _, item := range ports {
				pu := item.PublicPort
				pr := item.PrivatePort
				prInt, _ := strconv.Atoi(pr)
				privatePort := nat.Port(strconv.FormatInt(int64(prInt), 10) + "/tcp")
				portBinds[privatePort] = []nat.PortBinding{
					{
						HostIP:   "",
						HostPort: pu,
					},
				}

				exportPorts[privatePort] = struct{}{}
			}

			config.ExposedPorts = exportPorts
			hostConfig.PortBindings = portBinds
		}
	}

	// mount
	appMounts := appTemplate.Mounts
	if appMounts != nil && len(appMounts) > 0 {
		var binds []string
		for _, item := range appMounts {
			binds = append(binds, fmt.Sprintf("%s:%s", item.Source, item.Destination))
		}
		hostConfig.Binds = binds
	}

	// healthservice
	hvo := appTemplate.HealthConfig
	if hvo != nil {
		health := container.HealthConfig{
			Test: []string{
				"CMD-SHELL",
				hvo.Test,
			},
			Interval:    time.Duration(hvo.Interval) * time.Second,
			StartPeriod: time.Duration(hvo.StartPeriod) * time.Second,
			Timeout:     time.Duration(hvo.Timeout) * time.Second,
			Retries:     hvo.Retries,
		}

		config.Healthcheck = &health
	}

	// env
	envMap := appTemplate.Envs
	var envs []string
	if envMap != nil && len(envMap) > 0 {
		seqNum := strconv.Itoa(seq)
		for k, v := range envMap {
			nk := replaceParams(k, node.Ip, seqNum)
			nv := replaceParams(v, node.Ip, seqNum)
			env := fmt.Sprintf("%s=%s", nk, nv)
			envs = append(envs, env)
		}
		config.Env = envs
	}

	ch <- nodeLog.getLog(fmt.Sprintf("进行容器[%s]创建...", appName))
	w, err := cli.ContainerCreate(ctx, &config, &hostConfig, nil, nil, appName)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]创建失败%v", appName, err))
		return false, ch
	}

	ch <- nodeLog.getLog(fmt.Sprintf("进行容器[%s]启动...", appName))
	err = cli.ContainerStart(ctx, w.ID, types.ContainerStartOptions{})
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动失败%v", appName, err))
		return false, ch
	}

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动成功", appName))
	return true, ch
}

func replaceParams(s, ip, seq string) string {
	r := strings.ReplaceAll(s, "${ip}", ip)
	idx := strings.LastIndex(ip, ".")
	shortIp := ip
	if idx != -1 {
		shortIp = ip[idx+1:]
	}
	r = strings.ReplaceAll(r, "${shortIp}", shortIp)
	r = strings.ReplaceAll(r, "${seq}", seq)
	return r
}

type NodeLog struct {
	Ip string
}

func (n *NodeLog) getLog(info string) string {
	log := fmt.Sprintf("%s 节点[%s]%s", time.Now().Format(common.DefaultMillTimeFormat), n.Ip, info)
	return log
}

type ImagePullProgress struct {
	Status   string `json:"status"`
	Progress string `json:"progress,omitempty"`
}

func ExistsNode(id uint64) (bool, error) {
	return nodedao.ExistsNode(id)
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := nodedao.Search(name, pageNo, pageSize)
	if err != nil {
		return nil, err
	}

	nodeList := paginate.List.([]nodedao.Node)
	if len(nodeList) <= 0 {
		paginate.SetList([]NodeVO{})
		return paginate, nil
	}

	var nodeVOList []NodeVO
	if len(nodeList) <= 0 {
		paginate.SetList([]NodeVO{})
		return paginate, nil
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
	return paginate, nil
}
