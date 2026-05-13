package tagdao

import (
	"strings"
	"time"
)

type ImageTag struct {
	Id         uint       `json:"id"`
	ArtifactId uint       `json:"artifact_id"`
	Name       string     `json:"name"`
	PullTime   *time.Time `json:"pull_time"`
	PushTime   *time.Time `json:"push_time"`
}

type AppImageInfo struct {
	Id          uint
	Name        string
	Tags        string
	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (a *AppImageInfo) GetShortName() string {
	name := a.Name
	if name == "" {
		return ""
	}
	names := strings.Split(name, "/")
	if len(names) > 1 {
		return names[1]
	}
	return names[0]
}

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

// Harbor webhook payload types
type HarborWebhookPayload struct {
	Type      string     `json:"type"`
	OccurAt   int64      `json:"occur_at"`
	Operator  string     `json:"operator"`
	EventData EventData  `json:"event_data"`
}

type EventData struct {
	Resources  []WebhookResource `json:"resources"`
	Repository WebhookRepository `json:"repository"`
}

type WebhookResource struct {
	ResourceUrl string `json:"resource_url"`
	Tag         string `json:"tag"`
}

type WebhookRepository struct {
	Name         string `json:"name"`
	RepoFullName string `json:"repo_full_name"`
}
