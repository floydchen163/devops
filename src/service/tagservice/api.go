package tagservice

import (
	"devops/src/common"
	"devops/src/dao/tagdao"
	"encoding/json"
	"strings"
	"time"
)

func SyncImageInfos() *common.TimeTicker {
	webConfig := common.GetWebConfigInstance()
	timeTicker := common.NewTimeTicker(time.NewTicker(2*time.Minute), func() error {
		user := webConfig.GetHarborUser()
		password := webConfig.GetHarborPassword()
		url := webConfig.GetHarborUrl()
		repository := webConfig.GetHarborRepository()
		repositories := strings.Split(repository, ",")
		isHarbor := webConfig.GetHarborType()
		appInfos, err := CreateOperator(isHarbor, user, password, url).GetImageInfos(repositories)
		if err != nil {
			return nil
		}
		if appInfos != nil && len(appInfos) > 0 {
			saveOrUpdateAppInfos(appInfos)
		}
		return nil
	})
	go func() {
		timeTicker.Start()
	}()
	return timeTicker
}

func saveOrUpdateAppInfos(infos []tagdao.AppInfo) {
	if infos == nil || len(infos) <= 0 {
		return
	}

	var appImageInfos []tagdao.AppImageInfo
	for _, v := range infos {
		var tags string
		tagsBytes, err := json.Marshal(v.Tags)
		if err == nil {
			tags = string(tagsBytes)
		}

		now := time.Now()
		gmtCreate := &now
		if v.CreateTime != nil {
			gmtCreate = v.CreateTime
		}

		gmtModified := &now
		if v.UpdateTime != nil {
			gmtModified = v.UpdateTime
		}

		appImageInfo := tagdao.AppImageInfo{
			Id:          v.Id,
			Name:        v.Name,
			Tags:        tags,
			GmtCreate:   gmtCreate,
			GmtModified: gmtModified,
		}

		appImageInfos = append(appImageInfos, appImageInfo)
	}

	if len(appImageInfos) > 0 {
		DelTags(appImageInfos)
		AddTags(appImageInfos)
	}
}

func FetchAppInfo(appName string) *tagdao.AppInfo {
	return tagdao.FetchAppInfo(appName)
}

func HandleArtifactPushed(event *tagdao.HarborWebhookPayload) error {
	if event == nil || event.EventData.Repository.RepoFullName == "" {
		return common.OpsError("invalid webhook payload")
	}

	if len(event.EventData.Resources) == 0 {
		return common.OpsError("no resources in webhook payload")
	}

	imageName := event.EventData.Repository.RepoFullName
	tagName := event.EventData.Resources[0].Tag
	pushTime := time.Unix(event.OccurAt, 0)

	log.Info("webhook: artifact pushed - image: " + imageName + ", tag: " + tagName + ", time: " + pushTime.String())

	// look up existing record
	existing := tagdao.FetchAppInfo(imageName)
	now := time.Now()

	if existing != nil {
		// existing record found: add or update tag
		existingTag := make([]tagdao.AppTag, 0)
		if len(existing.Tags) > 0 {
			existingTag = existing.Tags
		}

		found := false
		var maxId uint = 0
		for i, t := range existingTag {
			if t.Id > maxId {
				maxId = t.Id
			}
			if t.Name == tagName {
				existingTag[i].PushTime = &pushTime
				found = true
				break
			}
		}

		if !found {
			newTag := tagdao.AppTag{
				Id:         maxId + 1,
				ArtifactId: maxId + 1,
				Name:       tagName,
				PushTime:   &pushTime,
			}
			existingTag = append(existingTag, newTag)
		}

		tagsBytes, err := json.Marshal(existingTag)
		if err != nil {
			log.Error("webhook: marshal tags error: " + err.Error())
			return err
		}

		updateInfo := tagdao.AppImageInfo{
			Tags:        string(tagsBytes),
			GmtModified: &now,
		}
		return tagdao.UpdateAppImageInfoByName(imageName, updateInfo)
	}

	// new record
	newTag := []tagdao.AppTag{
		{
			Id:         1,
			ArtifactId: 1,
			Name:       tagName,
			PushTime:   &pushTime,
		},
	}
	tagsBytes, err := json.Marshal(newTag)
	if err != nil {
		log.Error("webhook: marshal tags error: " + err.Error())
		return err
	}

	createInfo := tagdao.AppImageInfo{
		Name:        imageName,
		Tags:        string(tagsBytes),
		GmtCreate:   &now,
		GmtModified: &now,
	}
	return tagdao.CreateAppImageInfo(createInfo)
}

func FetchAllImages() ([]tagdao.ImagePath, error) {
	return tagdao.FetchAllImages()
}
