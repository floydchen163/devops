package opssync

import (
	"devops/src/common"
	"devops/src/dao/containerdao"
	"devops/src/dao/nodedao"
	"devops/src/logger"
	"devops/src/service/dockerservice/dockerproxy"
	"fmt"
	"github.com/docker/docker/api/types"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	log = logger.GetInstance()
)

type Sync interface {
	SyncInfo() (bool, error)
	SyncContainers(atOnce bool) (bool, error)
	GetSyncInfoTime() *time.Time
	GetSyncContainersTime() *time.Time
	SetSyncContainerFlag(flag bool)
}

type NodeSync struct {
	*nodedao.Node
	syncInfoTime       *time.Time
	syncContainersTime *time.Time
	syncFlag           bool
}

type PortsSlice []types.Port

func NewPortsSlice(ports []types.Port) PortsSlice {
	var ps PortsSlice = make([]types.Port, 0)
	if len(ports) > 0 {
		for i := 0; i < len(ports); i++ {
			ps = append(ps, ports[i])
		}
	}

	return ps
}

func (ps PortsSlice) Len() int {
	return len(ps)
}

func (ps PortsSlice) Less(i, j int) bool {
	return ps[i].PrivatePort < ps[j].PrivatePort
}

func (ps PortsSlice) Swap(i, j int) {
	ps[i], ps[j] = ps[j], ps[i]
}

type MountsSlice []types.MountPoint

func NewMountPointsSlice(mounts []types.MountPoint) MountsSlice {
	var ps MountsSlice = make([]types.MountPoint, 0)
	if len(mounts) > 0 {
		for i := 0; i < len(mounts); i++ {
			ps = append(ps, mounts[i])
		}
	}
	return ps
}

func (m MountsSlice) Len() int {
	return len(m)
}

func (m MountsSlice) Less(i, j int) bool {
	return strings.Compare(m[i].Source, m[j].Source) < 0
}

func (m MountsSlice) Swap(i, j int) {
	m[i], m[j] = m[j], m[i]
}

func (nc *NodeSync) GetSyncInfoTime() *time.Time {
	return nc.syncInfoTime
}

func (nc *NodeSync) GetSyncContainersTime() *time.Time {
	return nc.syncContainersTime
}

func (nc *NodeSync) SetSyncContainerFlag(flag bool) {
	nc.syncFlag = flag
}

func (nc *NodeSync) SyncInfo() (bool, error) {
	id := nc.Id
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
	nc.syncInfoTime = &now
	return true, nil
}

func (nc *NodeSync) SyncContainers(atOnce bool) (bool, error) {
	if !nc.syncFlag {
		return true, nil
	}

	now := time.Now()
	if !atOnce && nc.syncContainersTime != nil {
		if now.Sub(*nc.syncContainersTime) <= 3*time.Second {
			return true, nil
		}
	}

	id := nc.Id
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

	log.Info(fmt.Sprintf("begin sync container for node:%s----%v", dbNode.Ip, nc))
	dbContainers, err := containerdao.FetchNodeContainers(dbNode.Id)
	if err != nil {
		return false, err
	}

	success, err := SyncContainers(dbNode, dbContainers)
	now = time.Now()
	nc.syncContainersTime = &now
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
	idx := strings.LastIndex(image, ":")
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
				ports = ports + common.Enter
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
				mount = mount + common.Enter
			}
		}
	}

	status, exists := common.StatusMap[item.State]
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
