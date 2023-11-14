package containerdao

import (
	"strings"
	"time"
)

type Container struct {
	Id               uint       `json:"id"`
	NodeId           uint       `json:"nodeId"`
	ContainerId      string     `json:"containerId"`
	ContainerName    string     `json:"containerName"`
	ContainerImage   string     `json:"containerImage"`
	ImageVersion     string     `json:"imageVersion"`
	Command          string     `json:"command"`
	Status           int        `json:"status"`
	StatusInfo       string     `json:"statusInfo"`
	Ports            string     `json:"ports" gorm:"type:text"`
	Mount            string     `json:"mount" gorm:"type:text"`
	TargetStatus     int        `json:"targetStatus"`
	TargetStatusTime *time.Time `json:"targetStatusTime"`
	CreateTime       *time.Time `json:"createTime" gorm:"type:datetime"`
	GmtCreate        *time.Time `json:"gmtCreate" gorm:"type:datetime"`
	GmtModified      *time.Time `json:"gmtModified" gorm:"type:datetime"`
}

func (c *Container) GetShortContainerImage(imagePrefix string) string {
	result := c.ContainerImage
	if strings.Contains(result, imagePrefix) {
		result = strings.ReplaceAll(result, imagePrefix, "")
	}
	return result
}

func (c *Container) IsRecordLock() bool {
	return c.TargetStatus == 8 || c.TargetStatus == 9
}
