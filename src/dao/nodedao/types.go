package nodedao

import (
	"strings"
	"time"
)

type Node struct {
	Id               uint       `json:"id"`
	NodeName         string     `json:"nodeName"`
	Ip               string     `json:"ip"`
	Url              string     `json:"url"`
	Status           int        `json:"status"`
	ContainerRunning int        `json:"containerRunning"`
	ContainerPaused  int        `json:"containerPaused"`
	ContainerStop    int        `json:"containerStop"`
	Images           int        `json:"images"`
	KernelVersion    string     `json:"kernelVersion"`
	Cpus             int        `json:"cpus"`
	MemoryTotal      int64      `json:"memoryTotal"`
	ServerVersion    string     `json:"serverVersion"`
	GmtCreate        *time.Time `json:"gmtCreate"`
	GmtModified      *time.Time `json:"gmtModified"`
}

func (n *Node) GetDockerUrl() string {
	url := n.Url
	url = strings.ReplaceAll(url, "https://", "tcp://")
	url = strings.ReplaceAll(url, "http://", "tcp://")
	return url
}

func (n *Node) IsOnline() bool {
	s := n.Status
	return s >= 0
}
