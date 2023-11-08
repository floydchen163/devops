package dockerservice

import "time"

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
