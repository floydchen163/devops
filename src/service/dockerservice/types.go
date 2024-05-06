package dockerservice

import (
	"fmt"
	"github.com/docker/docker/api/types"
	"sync"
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

type NodeVO struct {
	Id               uint            `json:"id"`
	NodeName         string          `json:"nodeName"`
	Ip               string          `json:"ip"`
	Url              string          `json:"url"`
	Status           int             `json:"status"`
	StatusStr        string          `json:"statusStr"`
	ContainerRunning int             `json:"containerRunning"`
	ContainerPaused  int             `json:"containerPaused"`
	ContainerStop    int             `json:"containerStop"`
	Images           int             `json:"images"`
	KernelVersion    string          `json:"kernelVersion"`
	Cpus             int             `json:"cpus"`
	MemoryTotal      int64           `json:"memoryTotal"`
	ServerVersion    string          `json:"serverVersion"`
	GmtModifiedStr   string          `json:"gmtModifiedStr"`
	ServiceLines     []ServiceLineVO `json:"serviceLines"`
}

type ServiceLineVO struct {
	ServiceLineId   uint   `json:"serviceLineId"`
	ServiceLineName string `json:"serviceLineName"`
}

type ConnManager struct {
	connMap sync.Map
}

func newConnManager() *ConnManager {
	return &ConnManager{}
}

func (m *ConnManager) AddConn(execId string, conn *types.HijackedResponse) {
	m.connMap.Store(execId, conn)
}

func (m *ConnManager) GetConn(execId string) (*types.HijackedResponse, bool) {
	c, e := m.connMap.Load(execId)
	if !e {
		return nil, false
	}
	return c.(*types.HijackedResponse), e
}

func (m *ConnManager) RemoveConn(execId string) {
	m.connMap.Delete(execId)
}

var (
	connManager = newConnManager()
)

func GetConnManager() *ConnManager {
	return connManager
}

func (m *ConnManager) Close(execId string) {
	resp, ok := m.GetConn(execId)
	if !ok {
		return
	}
	responseClose(resp)
	m.RemoveConn(execId)
}

func (m *ConnManager) CloseAll() bool {
	result := true
	m.connMap.Range(func(key, value any) bool {
		resp := value.(*types.HijackedResponse)
		responseClose(resp)
		return result
	})
	return result
}

func responseClose(resp *types.HijackedResponse) {
	resp.Conn.Write([]byte{0x03, 0x0b})
	time.Sleep(40 * time.Millisecond)
	resp.Conn.Write([]byte(":q\n"))
	time.Sleep(40 * time.Millisecond)
	_, err := resp.Conn.Write([]byte("exit\n"))
	if err != nil {
		log.Error(fmt.Sprintf("send exist cause error:%v", err))
	}
	time.Sleep(40 * time.Millisecond)
	resp.CloseWrite()
	resp.Close()
}
