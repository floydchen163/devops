package dockerservice

import (
	"bufio"
	"context"
	"database/sql"
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/containerdao"
	"devops/src/dao/linedao"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice/dockerproxy"
	"devops/src/service/healthservice"
	"devops/src/service/nacosservice"
	"devops/src/service/noticeservice"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"go.uber.org/zap/buffer"
	"io"
	"math/rand"
	"sort"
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

	syncTime = sync.Map{}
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
	now := time.Now()
	operator, err := dockerproxy.CreateOperatorByNodeId(id)
	if err != nil {
		node := nodedao.Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		nodedao.UpdateNode(node)
		return false, err
	}

	info, err := operator.Info()
	if err != nil {
		node := nodedao.Node{
			Id:          id,
			Status:      -1,
			GmtModified: &now,
		}

		nodedao.UpdateNode(node)
		return false, err
	}

	node := nodedao.Node{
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
		Ticker: time.NewTicker(2 * time.Minute),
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
	for i, _ := range nodeList {
		k := i
		go func() {
			n := nodeList[k]
			defer wg.Done()
			success, err := Update(n.Id)
			if err != nil {
				doNotice(n, err.Error())
				log.Error(fmt.Sprintf("update node info cause error:%v", err))
				return
			}

			if !success {
				doNotice(n, "")
				return
			}

			success, err = SyncContainerList(n.Id, false)
			if err != nil {
				log.Error(fmt.Sprintf("sync container info cause error:%v", err))
			}
		}()
	}

	wg.Wait()

	doUpdateApp()
	return nil
}

func doNotice(node nodedao.Node, msg string) {
	config := common.GetLocalConfigInstance()
	tokens := config.Ding.Tokens
	token := tokens[rand.Intn(len(tokens))]
	msgContent := node.GetMsgContent(msg)
	msgVO := noticeservice.MsgVO{
		Title: "健康检查-发布",
		Msg:   msgContent,
		Token: token,
	}

	// 发送钉钉提醒
	noticeservice.AddMsg(msgVO)
}

func doUpdateApp() (bool, error) {
	paginate, err := appdao.SearchApps("", nil, 1, 2000)
	if err != nil {
		return false, err
	}

	appList := paginate.List.([]appdao.App)
	if len(appList) <= 0 {
		return true, nil
	}

	var appMap = make(map[string]appdao.App)
	var appNames []string
	for _, app := range appList {
		appMap[app.AppName] = app
		appNames = append(appNames, app.AppName)
	}

	containers, err := containerdao.FetchContainersByCondition(appNames, nil)
	if err != nil {
		return false, err
	}

	if len(containers) <= 0 {
		return true, nil
	}

	var containerMap = make(map[string](*[]containerdao.Container))
	for i, c := range containers {
		l, exists := containerMap[c.ContainerName]
		if !exists {
			t := make([]containerdao.Container, 0)
			l = &t
			containerMap[c.ContainerName] = &t
		}
		*l = append(*l, containers[i])
	}

	var updateObjs []appdao.App
	for k, v := range containerMap {
		app, ok := appMap[k]
		if !ok {
			continue
		}

		version := JudgeVersion(*v)
		imgVersion := sql.NullString{
			Valid:  true,
			String: version,
		}

		app.ImgVersion = imgVersion
		updateObjs = append(updateObjs, app)
	}

	return appdao.UpdateApps(updateObjs, []string{"img_version"})
}

type Pair struct {
	Key   string
	Value int
}

func JudgeVersion(containers []containerdao.Container) string {
	var versionMap = make(map[string]int)
	for _, item := range containers {
		k, exist := versionMap[item.ImageVersion]
		if !exist {
			versionMap[item.ImageVersion] = 1
		} else {
			versionMap[item.ImageVersion] = k + 1
		}
	}

	pairs := make([]Pair, len(versionMap))
	i := 0
	for k, v := range versionMap {
		pairs[i] = Pair{k, v}
		i++
	}

	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Value > pairs[j].Value })
	version := pairs[0].Key
	return version
}

func SyncContainerList(id uint, atOnce bool) (bool, error) {
	now := time.Now()
	lock := &SyncLock{
		LockTime: &now,
		Lock:     &sync.RWMutex{},
	}
	syncInfo, loaded := syncTime.LoadOrStore(id, lock)
	oldLock := syncInfo.(*SyncLock)
	if loaded {
		if now.Sub(*oldLock.LockTime) <= 3*time.Second {
			return true, nil
		}
	}

	oldLock.Lock.Lock()
	defer oldLock.Lock.Unlock()

	now = time.Now()
	if !atOnce && now.Sub(*oldLock.LockTime) <= 3*time.Second {
		return true, nil
	}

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

	log.Info(fmt.Sprintf("begin sync container for node:%s", dbNode.Ip))
	dbContainers, err := containerdao.FetchNodeContainers(dbNode.Id)
	if err != nil {
		return false, err
	}

	success, err := SyncContainers(dbNode, dbContainers)
	now = time.Now()
	oldLock.LockTime = &now
	syncTime.Store(id, oldLock)
	return success, err
}

func SyncContainers(nodeInfo *nodedao.Node, nodeContainers []containerdao.Container) (bool, error) {
	var containerMap = make(map[string]containerdao.Container)
	for i, item := range nodeContainers {
		containerMap[item.ContainerId] = nodeContainers[i]
	}

	url := nodeInfo.Url
	operator := dockerproxy.CreateOperator(url)

	containers, err := operator.List("")
	if err != nil {
		return false, err
	}

	var addList []containerdao.Container
	var delContainerIdList []string
	var updateList []containerdao.Container
	var containerIds []string
	for _, item := range containers {
		c := ConvertDbContainer(nodeInfo.Id, item)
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
					if time.Now().Sub(*targetStatusTime) > 5*time.Minute {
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
	portList := NewPortsSlice(item.Ports)
	size := len(portList)
	if size > 0 {
		sort.Sort(portList)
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

	mountList := NewMountPointsSlice(item.Mounts)
	size = len(mountList)
	if size > 0 {
		sort.Sort(mountList)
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

	operator := dockerproxy.CreateOperator(node.Url)

	return operator.Start(id)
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
		_, err := SyncStop(node, containerInfo.ContainerId, containerInfo.ContainerName)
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

	operator := dockerproxy.CreateOperator(node.Url)
	return operator.GetLogs(id)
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

	operator := dockerproxy.CreateOperator(node.Url)
	ci, err := operator.List(containerInfo.ContainerName)
	if err != nil {
		return false, err
	}

	imageId := ci[0].ImageID
	_, err = operator.Remove(id)
	if err != nil {
		return false, err
	}

	// 异步删除镜像
	go func() {
		operator.RemoveImage(imageId)
	}()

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
		// 下线服务
		_, err := SyncRestart(node, containerInfo.ContainerId, containerInfo.ContainerName)
		if err != nil {
			log.Error(fmt.Sprintf("restart container cause error:%v", err))
		}
		now := time.Now()
		updateObj := containerdao.Container{
			Id:               containerInfo.Id,
			TargetStatus:     0,
			TargetStatusTime: nil,
			Status:           3,
			GmtModified:      &now,
		}
		_, err = containerdao.UpdateContainer(updateObj, "target_status", "target_status_time", "status", "gmt_modified")
		if err != nil {
			log.Error(fmt.Sprintf("update container info cause error:%v", err))
		}
	}()

	return true, nil
}

func SyncRestart(node *nodedao.Node, containerId, containerName string) (bool, error) {
	operator := dockerproxy.CreateOperator(node.Url)
	containers, err := operator.List(containerName)
	if err != nil {
		return false, err
	}
	if containers == nil || len(containers) <= 0 {
		return false, nil
	}

	container := containers[0]
	status, exists := StatusMap[container.State]
	if !exists {
		status = 0
	}

	if status == 3 {
		app, err := appservice.GetAppByName(containerName)
		if err == nil {
			lineId := app.ServiceLineId
			nacos := common.GetLocalConfigInstance().Nacos
			nacosAddr := nacos.Address
			namespaceId := nacos.NamespaceId

			sl, err := linedao.LoadById(lineId)
			if err == nil && sl != nil && sl.Namespace.Valid {
				namespaceId = sl.Namespace.String
			}

			sn := app.ServiceName
			if sn.Valid && sn.String != "" {
				healthservice.DelayAlarm(sn.String, 1)
				nacosservice.DownService(nacosAddr, namespaceId, sn.String, node.Ip)
				// 优雅下线等待一分钟
				time.Sleep(time.Minute)
			}
		}
	}

	_, err = operator.Restart(containerId)
	if err != nil {
		return false, err
	}
	return true, nil
}

func SyncStop(node *nodedao.Node, containerId, containerName string) (bool, error) {
	app, err := appservice.GetAppByName(containerName)
	if err == nil {
		lineId := app.ServiceLineId
		nacos := common.GetLocalConfigInstance().Nacos
		nacosAddr := nacos.Address
		namespaceId := nacos.NamespaceId

		sl, err := linedao.LoadById(lineId)
		if err == nil && sl != nil && sl.Namespace.Valid {
			namespaceId = sl.Namespace.String
		}

		sn := app.ServiceName
		if sn.Valid && sn.String != "" {
			healthservice.DelayAlarm(sn.String, 1)
			nacosservice.DownService(nacosAddr, namespaceId, sn.String, node.Ip)
			// 优雅下线等待一分钟
			time.Sleep(time.Minute)
		}
	}

	operator := dockerproxy.CreateOperator(node.Url)
	_, err = operator.Stop(containerId)
	if err != nil {
		return false, err
	}

	return true, nil
}

// docker发布
func Deploy(nodeId, appId uint, version string, seq int, ch chan<- string) bool {
	defer close(ch)
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		ch <- fmt.Sprintf("%s 获取节点[%s]信息出现错误:%v", time.Now().Format(common.DefaultMillTimeFormat), nodeId, err)
		return false
	}

	nodeLog := NodeLog{
		Ip: node.Ip,
	}

	app, err := appservice.GetAppById(appId)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("获取应用[%s]出现错误%v", appId, err))
		return false
	}

	lineId := app.ServiceLineId

	sl, err := linedao.LoadById(lineId)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("获取业务线[%s]出现错误%v", sl.ServiceLineName, err))
		return false
	}

	appTemplate, err := appservice.GetAppTemplateVO(appId)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("获取应用模板[%s]出现错误%v", appId, err))
		return false
	}

	appName := appTemplate.AppName
	ch <- nodeLog.getLog(fmt.Sprintf("-----------开始部署容器[%s]----------", appName))
	harborAddress := common.GetWebConfigInstance().GetHarborAddress()
	imageUrl := fmt.Sprintf("%s/%s:%s", harborAddress, appTemplate.Image, version)

	nacos := common.GetLocalConfigInstance().Nacos
	nacosAddr := nacos.Address
	namespace := nacos.NamespaceId
	if sl != nil && sl.Namespace.Valid {
		namespace = sl.Namespace.String
	}

	operator := dockerproxy.CreateOperator(node.Url)
	ch <- nodeLog.getLog(fmt.Sprintf("进行应用[%s]查询...", appName))
	cn, err := operator.List(appTemplate.AppName)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("检查容器[%s]出现错误%v", appName, err))
		return false
	}

	// 容器存在
	if cn != nil && len(cn) > 0 {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]已存在, 进行容器删除...", appName))

		cid := cn[0].ID
		imageId := cn[0].ImageID
		image := cn[0].Image
		status, exists := StatusMap[cn[0].State]
		if !exists {
			status = 0
		}

		if status == 3 {
			// nacos下线
			serverName := appTemplate.ServiceName
			if serverName != "" {
				ch <- nodeLog.getLog(fmt.Sprintf("进行[%s]nacos服务下线...", serverName))
				_, err = nacosservice.DownService(nacosAddr, namespace, serverName, node.Ip)
				if err != nil {
					ch <- nodeLog.getLog(fmt.Sprintf("[%s]nacos服务下线失败:%v", serverName, err))
					// 继续
				}
				ch <- nodeLog.getLog(fmt.Sprintf("[%s]nacos服务下线,命名空间:%s,等待一分钟", serverName, namespace))
				for i := 6; i > 0; i-- {
					ch <- nodeLog.getLog(fmt.Sprintf("等待还剩%d秒", i*10))
					// 稍微提前点
					time.Sleep(9500 * time.Millisecond)
				}
			}

			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]进行停止操作...", appName, image))
			_, err = operator.Stop(cid)
			if err != nil {
				ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]停止失败%v...", appName, cn[0].Image, err))
				return false
			}
		}

		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]进行删除操作...", appName, image))
		_, err = operator.Remove(cid)
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]去除容器失败%v...", appName, err))
			return false
		}

		ch <- nodeLog.getLog(fmt.Sprintf("开始删除镜像[%s]...", image))
		_, err = operator.RemoveImage(imageId)
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("删除镜像[%s]失败%v...", image, err))
			return false
		}
	} else {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]不存在, 容器删除跳过...", appTemplate.AppName))
	}

	ch <- nodeLog.getLog(fmt.Sprintf("拉取应用镜像[%s]...", imageUrl))
	reader, err := operator.PullImage(imageUrl)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("拉取镜像[%s]信息出现错误:%v", imageUrl, err))
		return false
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

	ch <- nodeLog.getLog(fmt.Sprintf("进行容器[%s]创建", appName))
	config := container.Config{}
	config.Image = imageUrl
	config.StopTimeout = appTemplate.StopWait

	hostConfig := container.HostConfig{
		Privileged: true,
	}
	hostConfig.NetworkMode = container.NetworkMode(appTemplate.NetworkMode)

	memory := appTemplate.Memory
	cpus := appTemplate.Cpus

	if memory != nil && *memory != 0 {
		hostConfig.Memory = int64(*memory * 1024 * 1024)
	}

	if cpus != nil && *cpus != 0 {
		hostConfig.NanoCPUs = int64((*cpus) * 1000000000)
	}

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

	// health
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

	w, err := operator.Create(&config, &hostConfig, appName)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]创建失败%v", appName, err))
		return false
	}

	ch <- nodeLog.getLog(fmt.Sprintf("进行容器[%s]启动...", appName))
	_, err = operator.Start(w.ID)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动失败%v", appName, err))
		return false
	}

	// 更快更新
	go func() {
		SyncContainerList(nodeId, true)
	}()

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动成功", appName))
	checkUrl := appTemplate.HealthCheckUrl
	if checkUrl == "" {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查未设置，跳过", appName))
		return true
	}

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]进行外部健康检查%s", appName, checkUrl))
	now := time.Now()

	url := appTemplate.GetHealthUrl(node.Ip)
	var result = false
	for {
		healthChecker := healthservice.CreateHealthChecker(uint(*appTemplate.HealthCheckType), url)
		result, err = healthChecker.Check()
		t := time.Now()
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查出现错误%v", appName, err))
		}

		// 健康检查成功或者超过6分钟
		if result || t.Sub(now) > common.DefaultCheckTimeout*time.Minute {
			break
		}

		time.Sleep(5 * time.Second)
	}

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查%t", appName, result))
	return result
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

func InspectContainer(id string) (string, error) {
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

	operator := dockerproxy.CreateOperator(node.Url)
	jsonObj, err := operator.Inspect(id)
	if err != nil {
		return "", err
	}

	var buff buffer.Buffer
	err = PrettyEncode(jsonObj, &buff)
	if err != nil {
		return "", err
	}
	return buff.String(), nil
}

func PrettyEncode(data interface{}, out io.Writer) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", " ")
	if err := enc.Encode(data); err != nil {
		return err
	}
	return nil
}

func FetchContainer(id string) (*containerdao.Container, error) {
	return containerdao.FetchContainer(id)
}
