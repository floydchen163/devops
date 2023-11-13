package dockerservice

import (
	"github.com/docker/docker/api/types"
	"strings"
	"time"
)

type ContainerVO struct {
	Id               uint       `json:"id"`
	NodeId           uint       `json:"nodeId"`
	Ip               string     `json:"ip,omitempty"`
	Permission       bool       `json:"permission"`
	ContainerId      string     `json:"containerId"`
	ContainerName    string     `json:"containerName"`
	ContainerImage   string     `json:"containerImage"`
	ImageVersion     string     `json:"imageVersion"`
	Command          string     `json:"command"`
	Status           int        `json:"status"`
	StatusInfo       string     `json:"statusInfo"`
	Ports            string     `json:"ports"`
	Mount            string     `json:"mount"`
	TargetStatus     int        `json:"targetStatus"`
	TargetStatusTime *time.Time `json:"targetStatusTime"`
	CreateTime       string     `json:"createTime"`
	GmtModified      string     `json:"gmtModified"`
	IsLock           bool       `json:"recordLock"`
}

type ContainerResource struct {
	NodeName   string        `json:"nodeName"`
	Containers []ContainerVO `json:"containers"`
	Total      int           `json:"total"`
}

type NodeVO struct {
	Id               uint   `json:"id"`
	NodeName         string `json:"nodeName"`
	Ip               string `json:"ip"`
	Url              string `json:"url"`
	Status           int    `json:"status"`
	StatusStr        string `json:"statusStr"`
	ContainerRunning int    `json:"containerRunning"`
	ContainerPaused  int    `json:"containerPaused"`
	ContainerStop    int    `json:"containerStop"`
	Images           int    `json:"images"`
	KernelVersion    string `json:"kernelVersion"`
	Cpus             int    `json:"cpus"`
	MemoryTotal      int64  `json:"memoryTotal"`
	ServerVersion    string `json:"serverVersion"`
	GmtModifiedStr   string `json:"gmtModifiedStr"`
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
