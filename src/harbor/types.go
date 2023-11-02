package harbor

import (
	"strings"
	"time"
)

type AppInfo struct {
	Id         uint   `json:"id"`
	Name       string `json:"name"`
	ShortName  string
	CreateTime *time.Time `json:"creation_time,omitempty"`
	UpdateTime *time.Time `json:"update_time,omitempty"`
	Tags       []AppTag   `json:"tags,omitempty"`
}

type ImagePath struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
}

type Artifacts struct {
	Tags []AppTag `json:"tags"`
}

type AppTag struct {
	Id         uint       `json:"id"`
	ArtifactId uint       `json:"artifact_id"`
	Name       string     `json:"name"`
	PullTime   *time.Time `json:"pull_time"`
	PushTime   *time.Time `json:"push_time"`
}

func (a *AppInfo) GetShortName() string {
	idx := strings.Index(a.Name, "/")
	shortName := a.Name[idx+1:]
	return shortName
}
