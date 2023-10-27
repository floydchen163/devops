package dockerservice

import "time"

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
