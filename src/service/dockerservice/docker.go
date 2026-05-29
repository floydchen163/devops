package dockerservice

import (
	"bufio"
	"context"
	"database/sql"
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/containerdao"
	"devops/src/dao/deploylogdao"
	"devops/src/dao/healthstatusdao"
	"devops/src/dao/linedao"
	"devops/src/dao/linenode"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"devops/src/service/appfileservice"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice/dockerproxy"
	"devops/src/service/healthservice"
	"devops/src/service/nacosservice"
	"devops/src/service/noticeservice"
	"devops/src/service/opssync"
	"encoding/json"
	"fmt"
	"github.com/Knetic/govaluate"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/robfig/cron"
	"go.uber.org/zap/buffer"
	"io"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	log = logger.GetInstance()

	restartPolicyMap = map[string]container.RestartPolicy{
		"always": container.RestartPolicy{
			Name:              "always",
			MaximumRetryCount: 0,
		},
	}
)

const (
	Ip         = "ip"
	ShortIp    = "shortIp"
	Seq        = "seq"
	VarPattern = "\\${.*?}"
)

func DeleteNode(id uint64) (bool, error) {
	success, err := nodedao.DeleteNode(id)
	if err != nil {
		return false, err
	}
	success, err = containerdao.DeleteContainersByNodeId(uint(id))
	if err != nil {
		return false, err
	}

	return success, nil
}

func Add(url string) (uint, error) {
	dbNode, err := nodedao.FetchNodeByUrl(url)
	if *dbNode != (nodedao.Node{}) {
		return 0, common.OpsError("当前Node已经存在！")
	}

	ctx := context.Background()
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	defer func() {
		if cli != nil {
			cli.Close()
		}
	}()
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

func Modify(id uint) (bool, error) {
	dbNode, err := nodedao.FetchNode(id)
	if *dbNode == (nodedao.Node{}) {
		return false, common.OpsError("当前Node不存在！")
	}

	now := time.Now()
	node := nodedao.Node{
		Id:          id,
		GmtModified: &now,
	}

	success, err := nodedao.UpdateNode(node, "gmt_modified")
	if err != nil {
		return false, err
	}
	return success, nil
}

func SyncInfo() *common.TimeTicker {
	timeTicker := common.NewTimeTicker(time.NewTicker(2*time.Minute), doSyncApp)
	go func() {
		timeTicker.Start()
	}()
	return timeTicker
}

func removeImages() {
	nodeList, err := nodedao.FetchAllNodes()
	if err != nil {
		log.Error(fmt.Sprintf("---remove images fetch node list cause error:%v", err))
		return
	}

	size := len(nodeList)
	if size <= 0 {
		log.Info("---remove images node list is empty, skip")
		return
	}

	for _, node := range nodeList {
		url := node.Url
		operator := dockerproxy.CreateOperator(url)
		report, err := operator.ImagePrune()
		if err != nil {
			log.Error(fmt.Sprintf("---remove images fetch image list cause error:%v", err))
			continue
		}

		log.Info(fmt.Sprintf("node:[%s] delete images[%d]", node.NodeName, report.SpaceReclaimed))
	}
}

func RemoveUnusedImages() {
	c := cron.New()
	c.AddFunc("0 0 1 * * ?", removeImages)
	c.Start()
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
	limiter := common.NewLimit(10)
	for i, _ := range nodeList {
		n := nodeList[i]
		limiter.Run(func() {
			defer wg.Done()
			opsSync := opssync.GetSync(n)
			success, err := opsSync.SyncInfo()
			if err != nil {
				doNotice(n, err.Error())
				log.Error(fmt.Sprintf("update node info cause error:%v", err))
				return
			}

			if !success {
				doNotice(n, "")
				return
			}

			opsSync.SyncContainers(false)
			if err != nil {
				log.Error(fmt.Sprintf("sync container info cause error:%v", err))
			}
		})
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

	if !config.Ding.Enable {
		return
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

	now := time.Now()
	oneMonthBefore := now.Add(-30 * 24 * time.Hour)
	deploylogdao.DeleteDeployLogs(&oneMonthBefore)
	log := deploylogdao.DeployLog{
		AppName:     container.ContainerName,
		Instance:    node.Ip,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	deploylogdao.AddDeployLog(&log)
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
	//ci, err := operator.List(containerInfo.ContainerName)
	//if err != nil {
	//	return false, err
	//}

	//imageId := ci[0].ImageID
	_, err = operator.Remove(id)
	if err != nil {
		return false, err
	}

	// 异步删除镜像
	//go func() {
	//	operator.RemoveImage(imageId)
	//}()

	_, err = containerdao.DeleteContainer(id)
	if err != nil {
		return false, err
	}
	return true, nil
}

func RestartContainer(id string, wait bool) (bool, error) {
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
		_, err := SyncRestart(node, containerInfo.ContainerId, containerInfo.ContainerName, wait)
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

func SyncRestart(node *nodedao.Node, containerId, containerName string, wait bool) (bool, error) {
	operator := dockerproxy.CreateOperator(node.Url)
	containers, err := operator.List(containerName)
	if err != nil {
		return false, err
	}
	if containers == nil || len(containers) <= 0 {
		return false, nil
	}

	container := containers[0]
	status, exists := common.StatusMap[container.State]
	if !exists {
		status = 0
	}

	if wait && status == 3 {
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
				go healthservice.DelayAlarm(sn.String, 1)
				nacosservice.DownService(nacosAddr, namespaceId, sn.String, node.Ip)
				// 优雅下线等待一分钟
				time.Sleep(30 * time.Second)
			}
		}
	}

	now := time.Now()
	oneMonthBefore := now.Add(-30 * 24 * time.Hour)
	deploylogdao.DeleteDeployLogs(&oneMonthBefore)
	log := deploylogdao.DeployLog{
		AppName:     containerName,
		Instance:    node.Ip,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	deploylogdao.AddDeployLog(&log)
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
			go healthservice.DelayAlarm(sn.String, 1)
			nacosservice.DownService(nacosAddr, namespaceId, sn.String, node.Ip)
			// 优雅下线等待30秒
			time.Sleep(30 * time.Second)
		}
	}

	operator := dockerproxy.CreateOperator(node.Url)
	_, err = operator.Stop(containerId)
	if err != nil {
		return false, err
	}

	// 应用不存在，则直接返回成功
	if app == nil {
		return true, nil
	}
	appTemplate, err := appdao.GetAppTemplate(app.Id)
	if err != nil {
		return false, err
	}

	if *appTemplate == (appdao.AppTemplate{}) {
		return true, nil
	}

	t1 := time.Now()
	inst := fmt.Sprintf("%s:%s", node.Ip, appTemplate.HealthCheckUrl)
	dbHealthStatus, _ := healthstatusdao.LoadByAppNameAndInstance(app.AppName, inst)
	if dbHealthStatus == nil {
		dbHealthStatus = &healthstatusdao.HealthStatus{
			AppName:      app.AppName,
			Instance:     inst,
			HealthStatus: false,
			GmtCreate:    &t1,
			GmtModified:  &t1,
		}
		_, err = healthstatusdao.AddHealthStatus(dbHealthStatus)
	} else {
		dbHealthStatus.GmtModified = &t1
		dbHealthStatus.HealthStatus = false
		_, err = healthstatusdao.UpdateHealthStatus(dbHealthStatus, "gmt_modified", "health_status", "id")
	}

	return true, nil
}

func downHealthCheck(appName, ip string) {
	// 取消健康检查
	now := time.Now()
	oneMonthBefore := now.Add(-30 * 24 * time.Hour)
	deploylogdao.DeleteDeployLogs(&oneMonthBefore)
	deployLog := deploylogdao.DeployLog{
		AppName:     appName,
		Instance:    ip,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	deploylogdao.AddDeployLog(&deployLog)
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

	// 设置容器状态为不健康
	t1 := time.Now()
	inst := fmt.Sprintf("%s:%s", node.Ip, appTemplate.HealthCheckUrl)
	dbHealthStatus, _ := healthstatusdao.LoadByAppNameAndInstance(appName, inst)
	if dbHealthStatus == nil {
		dbHealthStatus = &healthstatusdao.HealthStatus{
			AppName:      appName,
			Instance:     inst,
			HealthStatus: false,
			GmtCreate:    &t1,
			GmtModified:  &t1,
		}
		_, err = healthstatusdao.AddHealthStatus(dbHealthStatus)
	} else {
		dbHealthStatus.GmtModified = &t1
		dbHealthStatus.HealthStatus = false
		_, err = healthstatusdao.UpdateHealthStatus(dbHealthStatus, "gmt_modified", "health_status", "id")
	}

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

	nodeSync := opssync.GetSync(*node)
	defer nodeSync.SetSyncContainerFlag(true)

	// 容器存在
	if cn != nil && len(cn) > 0 {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]已存在, 进行容器删除...", appName))

		cid := cn[0].ID
		image := cn[0].Image
		status, exists := common.StatusMap[cn[0].State]
		if !exists {
			status = 0
		}

		if status == 3 {
			// nacos下线
			serverName := appTemplate.ServiceName
			if serverName != "" {
				ch <- nodeLog.getLog(fmt.Sprintf("进行[%s]nacos服务下线...", serverName))
				go healthservice.DelayAlarm(serverName, 1)
				_, err = nacosservice.DownService(nacosAddr, namespace, serverName, node.Ip)
				if err != nil {
					ch <- nodeLog.getLog(fmt.Sprintf("[%s]nacos服务下线失败:%v", serverName, err))
					// 继续
				}
				ch <- nodeLog.getLog(fmt.Sprintf("[%s]nacos服务下线,命名空间:%s,等待30秒", serverName, namespace))
				for i := 3; i > 0; i-- {
					ch <- nodeLog.getLog(fmt.Sprintf("等待还剩%d秒", i*10))
					// 稍微提前点
					time.Sleep(9800 * time.Millisecond)
				}
			}

			downHealthCheck(appName, node.Ip)
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]进行停止操作...", appName, image))
			_, err = operator.Stop(cid)
			if err != nil {
				ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]停止失败%v...", appName, cn[0].Image, err))
				// 强制remove， 所以只打日志
				//return false
			}
		} else {
			downHealthCheck(appName, node.Ip)
		}

		nodeSync.SetSyncContainerFlag(false)
		log.Info(fmt.Sprintf("-------nodeSync:%v----", nodeSync))
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]版本[%s]进行删除操作...", appName, image))
		_, err = operator.Remove(cid)
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]去除容器失败%v...", appName, err))
			return false
		}
	} else {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]不存在, 容器删除跳过...", appTemplate.AppName))
		downHealthCheck(appName, node.Ip)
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

	user := appTemplate.User
	if strings.Trim(user, " ") != "" {
		config.User = user
	}

	hostConfig := container.HostConfig{}
	if appTemplate.Privileged {
		hostConfig.Privileged = true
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
	var realEnvMap = map[string]interface{}{}
	if envMap != nil && len(envMap) > 0 {
		ip := node.Ip
		idx := strings.LastIndex(ip, ".")
		shortIp := ip
		if idx != -1 {
			shortIp = ip[idx+1:]
		}
		realEnvMap[Ip] = ip
		realEnvMap[ShortIp] = shortIp
		realEnvMap[Seq] = seq

		var valsEnvs, commonEnvs = map[string]string{}, map[string]string{}
		for k, v := range envMap {
			isVals := HasVals(v)
			if isVals {
				valsEnvs[k] = v
			} else {
				commonEnvs[k] = v
			}
		}

		if commonEnvs != nil && len(commonEnvs) > 0 {
			for k, v := range commonEnvs {
				realEnvMap[k] = v
				env := fmt.Sprintf("%s=%s", k, v)
				envs = append(envs, env)
			}
		}

		if valsEnvs != nil && len(valsEnvs) > 0 {
			for k, v := range valsEnvs {
				num := 0
				nv := ParseVals(&num, v, realEnvMap)
				realEnvMap[k] = nv
				env := fmt.Sprintf("%s=%s", k, nv)
				envs = append(envs, env)
			}
		}
		config.Env = envs
	}

	if appTemplate.CmdEnabled {
		var cmds []string
		if appTemplate.CmdText != "" {
			cmds = append(cmds, appTemplate.CmdText)
			if appTemplate.CmdArgs != "" {
				args := strings.Split(appTemplate.CmdArgs, " ")
				if len(args) > 0 {
					for _, item := range args {
						if item == "" {
							continue
						}
						cmds = append(cmds, strings.Trim(item, " "))
					}
				}
			}
			config.Cmd = cmds
		}
	}

	w, err := operator.Create(&config, &hostConfig, appName)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]创建失败%v", appName, err))
		return false
	}

	now := time.Now()
	fileMap, err := appfileservice.GetAppFileMapByAppId(uint64(appId))
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]获取文件拷贝信息失败%v", appName, err))
		return false
	}
	if len(fileMap) > 0 {
		for k, v := range fileMap {
			c := v
			filePath := k
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]开始写文件[%s]", appName, filePath))

			content := c.Content
			if c.IsParseVals && realEnvMap != nil && len(realEnvMap) > 0 {
				num := 0
				content = ParseVals(&num, content, realEnvMap)
			}
			_, err = operator.CopyToContainer(w.ID, "/", filePath, content)
			if err != nil {
				ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]写入文件失败%v", appName, err))
				return false
			}
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]完成写文件[%s]", appName, filePath))
		}
	}

	ch <- nodeLog.getLog(fmt.Sprintf("进行容器[%s]启动...", appName))
	_, err = operator.Start(w.ID)
	if err != nil {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动失败%v", appName, err))
		return false
	}

	// 更快更新
	go func() {
		nodeSync.SetSyncContainerFlag(true)
		nodeSync.SyncContainers(true)
	}()

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]启动成功", appName))
	checkUrl := appTemplate.HealthCheckUrl
	if checkUrl == "" {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查未设置，跳过", appName))
		return true
	}

	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]进行外部健康检查%s", appName, checkUrl))
	url := appTemplate.GetHealthUrl(node.Ip)
	var result = false
	for {
		healthChecker := healthservice.CreateHealthChecker(uint(*appTemplate.HealthCheckType), url)
		result, err = healthChecker.Check()
		t := time.Now()
		if err != nil {
			ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查出现错误%v", appName, err))
		}

		// 健康检查成功或者超过8分钟
		if result || t.Sub(now) > common.DefaultCheckTimeout*time.Minute {
			break
		}

		time.Sleep(5 * time.Second)
	}

	// 更新状态
	t2 := time.Now()
	dbHealthStatus.GmtModified = &t2
	dbHealthStatus.HealthStatus = result
	_, err = healthstatusdao.UpdateHealthStatus(dbHealthStatus, "gmt_modified", "health_status", "id")
	ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]外部健康检查%t", appName, result))
	if !result {
		ch <- nodeLog.getLog(fmt.Sprintf("容器[%s]健康检查失败，请检查", appName))
	}
	return result
}

func HasVals(s string) bool {
	matches := common.FindArgs(s, VarPattern)
	return matches != nil && len(matches) > 0
}

func ParseVals(num *int, s string, envMap map[string]interface{}) string {
	*num = *num + 1
	result := s
	matches := common.FindArgs(s, VarPattern)
	if matches == nil || len(matches) <= 0 || *num > 10 {
		return result
	}

	for _, item := range matches {
		expr, err := govaluate.NewEvaluableExpression(item)
		if err != nil {
			continue
		}

		exprVal, err := expr.Evaluate(envMap)
		if err != nil || exprVal == nil {
			return result
		}
		var aa = ""
		switch exprVal.(type) {
		case string:
			aa = exprVal.(string)
			break
		case int64:
			aa = strconv.Itoa(int(exprVal.(int64)))
			break
		case int32:
			aa = strconv.Itoa(int(exprVal.(int32)))
			break
		case int16:
			aa = strconv.Itoa(int(exprVal.(int16)))
			break
		case int8:
			aa = strconv.Itoa(int(exprVal.(int8)))
			break
		case uint:
			aa = strconv.Itoa(int(exprVal.(uint)))
			break
		case uint8:
			aa = strconv.Itoa(int(exprVal.(uint8)))
			break
		case uint16:
			aa = strconv.Itoa(int(exprVal.(uint16)))
			break
		case uint32:
			aa = strconv.Itoa(int(exprVal.(uint32)))
			break
		case uint64:
			aa = strconv.Itoa(int(exprVal.(uint64)))
			break
		case float32:
			aa = strconv.Itoa(int(exprVal.(float32)))
			break
		case float64:
			aa = strconv.Itoa(int(exprVal.(float64)))
			break
		default:
			aa = exprVal.(string)
		}
		result = strings.ReplaceAll(result, "${"+item+"}", aa)
	}

	return ParseVals(num, result, envMap)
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

func FetchNodeById(id uint) (*nodedao.Node, error) {
	return nodedao.FetchNode(id)
}

func Search(name string, serviceLineId uint, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := nodedao.Search(name, serviceLineId, pageNo, pageSize)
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

	var nodeIds []uint
	for _, item := range nodeList {
		nodeIds = append(nodeIds, item.Id)
	}

	lineNodeMap, _ := linenode.FetchNodeLineMap(nodeIds)
	lineMap := map[uint]linedao.ServiceLine{}
	if len(lineNodeMap) > 0 {
		var lineIds []uint
		for _, v := range lineNodeMap {
			var els []uint = v
			for _, v := range els {
				lineIds = append(lineIds, v)
			}
		}

		if len(lineIds) > 0 {
			lineMap, err = linedao.LoadByIds(lineIds)
			if err != nil {
				lineMap = map[uint]linedao.ServiceLine{}
			}
		}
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

		serviceLines, exists := lineNodeMap[item.Id]
		if exists {
			var serviceLineList []ServiceLineVO
			for _, serviceLineId := range serviceLines {
				serviceLine, exists := lineMap[serviceLineId]
				if exists {
					serviceLineVO := ServiceLineVO{
						ServiceLineName: serviceLine.ServiceLineName,
						ServiceLineId:   serviceLine.Id,
					}
					serviceLineList = append(serviceLineList, serviceLineVO)
				}
			}

			nodeVo.ServiceLines = serviceLineList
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

func HasSeq(str string) bool {
	result := false
	matches := common.FindArgs(str, VarPattern)
	if matches != nil && len(matches) > 0 {
		for _, m := range matches {
			if strings.Contains(m, Seq) {
				result = true
				break
			}
		}
		return result
	}
	return result
}
