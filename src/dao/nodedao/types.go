package nodedao

import (
	"devops/src/common"
	"go.uber.org/zap/buffer"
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
	ServiceLineId    uint       `json:"serviceLineId"`
	GmtCreate        *time.Time `json:"gmtCreate"`
	GmtModified      *time.Time `json:"gmtModified"`
}

func (n *Node) GetMsgContent(err string) string {
	buf := buffer.Buffer{}
	buf.AppendString("## <font color='red'>节点下线告警</font>")
	buf.AppendString(common.Enter)
	buf.AppendString("#### 节点名称:")
	buf.AppendString(n.NodeName)
	buf.AppendString(common.Enter)
	buf.AppendString("#### 节点IP:")
	buf.AppendString(n.Ip)
	buf.AppendString(common.Enter)
	buf.AppendString("#### 下线时间:")
	buf.AppendString(time.Now().Format(common.DefaultTimeFormat))
	buf.AppendString(common.Enter)
	if err != "" {
		buf.AppendString("#### 错误信息:")
		buf.AppendString(err)
		buf.AppendString(common.Enter)
	}
	return buf.String()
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
