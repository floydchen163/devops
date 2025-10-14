package tagservice

import (
	"devops/src/common"
	"devops/src/dao/tagdao"
	"encoding/json"
	"strings"
	"time"
)

func SyncImageInfos() {
	webConfig := common.GetWebConfigInstance()
	timeTicker := common.TimeTicker{
		Ticker: time.NewTicker(4 * time.Minute),
		Runner: func() error {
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
		},
	}
	go func() {
		timeTicker.Start()
	}()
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

func FetchAllImages() ([]tagdao.ImagePath, error) {
	return tagdao.FetchAllImages()
}
