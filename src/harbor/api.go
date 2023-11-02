package harbor

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/tagservice"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	ImageInfoTable    string = "app_image_info"
	ImageAppUrlFormat string = "%s/api/v2.0/projects/%s/repositories"
	ImageTagUrlFormat string = "%s/api/v2.0/projects/%s/repositories/%s/artifacts"
)

func SyncHarborInfo() {
	webConfig := model.GetWebConfigInstance()
	timeTicker := common.TimeTicker{
		Ticker: time.NewTicker(2 * time.Minute),
		Runner: func() error {
			user := webConfig.GetHarborUser()
			password := webConfig.GetHarborPassword()
			url := webConfig.GetHarborUrl()
			repository := webConfig.GetHarborRepository()
			repositories := strings.Split(repository, ",")
			var appInfos []AppInfo
			for _, rep := range repositories {
				infos := fetchDockerImages(user, password, url, rep)
				if infos != nil && len(infos) > 0 {
					appInfos = append(appInfos, infos...)
				}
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

func saveOrUpdateAppInfos(infos []AppInfo) {
	if infos == nil || len(infos) <= 0 {
		return
	}

	var appImageInfos []model.AppImageInfo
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

		appImageInfo := model.AppImageInfo{
			Id:          v.Id,
			Name:        v.Name,
			Tags:        tags,
			GmtCreate:   gmtCreate,
			GmtModified: gmtModified,
		}

		appImageInfos = append(appImageInfos, appImageInfo)
	}

	if len(appImageInfos) > 0 {
		tagservice.DelTags(appImageInfos)
		tagservice.AddTags(appImageInfos)
	}
}

func fetchDockerImages(user, password, host, repository string) []AppInfo {
	log := logger.GetInstance()
	urlPath := fmt.Sprintf(ImageAppUrlFormat, host, repository)
	params := make(map[string]string)
	params["page"] = "1"
	params["page_size"] = common.DefaultOnePageSize

	authInfo := common.AuthorizationHeader(user, password)
	headers := make(map[string]string)
	headers[common.AUTHORIZATION] = authInfo

	requestInfo := common.DefaultRequestInfo{
		Url:     urlPath,
		Data:    params,
		Method:  common.GET,
		Headers: headers,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error("fetch harbor info cause error:" + err.Error())
		return nil
	}

	var appInfos []AppInfo
	err = json.Unmarshal(bytes, &appInfos)
	if err != nil {
		log.Error("harbor info parse error:" + err.Error())
	}

	t0 := time.Now()
	if appInfos != nil && len(appInfos) > 0 {
		var wg sync.WaitGroup
		wg.Add(len(appInfos))
		for i, v := range appInfos {
			// 解决 artifacts带url特殊符号问题，比如 fhl/prod/track
			shortName := url.QueryEscape(url.QueryEscape(v.GetShortName()))
			idx := i
			go func() {
				//t1 := time.Now()
				appTags := FetchAppTags(authInfo, host, repository, shortName)
				//log.Info("fetch " + shortName + " spent time:" + time.Now().Sub(t1).String())
				if appTags != nil {
					appInfos[idx].Tags = appTags
				}
				wg.Done()
			}()
		}

		wg.Wait()
	}
	log.Info("all fetch  spent time:" + time.Now().Sub(t0).String())
	return appInfos
}

func FetchAppTags(authInfo, host, repository, appName string) []AppTag {
	log := logger.GetInstance()
	tagUrl := fmt.Sprintf(ImageTagUrlFormat, host, repository, appName)
	var tagParams = make(map[string]string, 5)
	tagParams["with_scan_overview"] = "false"
	tagParams["with_tag"] = "true"
	tagParams["with_label"] = "false"
	tagParams["page"] = "1"
	tagParams["page_size"] = "50"

	headers := make(map[string]string)
	headers["Authorization"] = authInfo

	tagRequestInfo := common.DefaultRequestInfo{
		Url:     tagUrl,
		Data:    tagParams,
		Method:  common.GET,
		Headers: headers,
	}
	bytes, err := tagRequestInfo.DoRequest()

	if err != nil {
		log.Error("fetch harbor info cause error:" + err.Error())
		return nil
	}

	var artifacts []Artifacts
	err = json.Unmarshal(bytes, &artifacts)
	if err != nil {
		log.Error("harbor info parse error:" + err.Error())
		return nil
	}

	if artifacts == nil || len(artifacts) <= 0 {
		return nil
	}

	tags := make([]AppTag, 0)
	if artifacts != nil && len(artifacts) > 0 {
		for _, v := range artifacts {
			if v.Tags != nil && len(v.Tags) > 0 {
				tags = append(tags, v.Tags[0])
			}
		}
	}
	return tags
}

func FetchAppInfo(appName string) *AppInfo {
	log := logger.GetInstance()
	appImageInfo := model.AppImageInfo{}
	database := service.GetPool().Table(ImageInfoTable)
	if database.Where("name=?", appName).Find(&appImageInfo).Error != nil {
		return nil
	}

	tagInfos := appImageInfo.Tags
	if tagInfos == "" {
		log.Error("tags is empty for:" + appName)
		return nil
	}

	tags := new([]AppTag)
	err := json.Unmarshal([]byte(tagInfos), tags)
	if err != nil {
		log.Error("tags parse error for:" + appName)
		return nil
	}

	result := AppInfo{
		Id:         appImageInfo.Id,
		Name:       appImageInfo.Name,
		ShortName:  appImageInfo.GetShortName(),
		CreateTime: appImageInfo.GmtCreate,
		UpdateTime: appImageInfo.GmtModified,
		Tags:       *tags,
	}

	return &result
}

func FetchAllImages() ([]ImagePath, error) {
	db := service.GetPool()
	table := db.Table(ImageInfoTable)
	var appInfos []ImagePath
	err := table.Select("id", "name").Find(&appInfos).Error
	if err != nil {
		return nil, err
	}
	return appInfos, nil
}
