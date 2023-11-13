package tagservice

import (
	"devops/src/common"
	"devops/src/dao/tagdao"
	"devops/src/logger"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	ImageAppUrlFormat string = "%s/api/v2.0/projects/%s/repositories"
	ImageTagUrlFormat string = "%s/api/v2.0/projects/%s/repositories/%s/artifacts"
)

func SyncHarborInfo() {
	webConfig := common.GetWebConfigInstance()
	timeTicker := common.TimeTicker{
		Ticker: time.NewTicker(2 * time.Minute),
		Runner: func() error {
			user := webConfig.GetHarborUser()
			password := webConfig.GetHarborPassword()
			url := webConfig.GetHarborUrl()
			repository := webConfig.GetHarborRepository()
			repositories := strings.Split(repository, ",")
			var appInfos []tagdao.AppInfo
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

func fetchDockerImages(user, password, host, repository string) []tagdao.AppInfo {
	log := logger.GetInstance()
	urlPath := fmt.Sprintf(ImageAppUrlFormat, host, repository)
	params := make(map[string]string)
	params["page"] = "1"
	params["page_size"] = common.DefaultOnePageSize

	authInfo := common.AuthorizationHeader(user, password)
	log.Info(fmt.Sprintf("urlPath:%s auth info:%s", urlPath, authInfo))
	headers := make(map[string]string)
	headers[common.AUTHORIZATION] = authInfo

	client := common.GetTlsHttpClientInstance()

	requestInfo := common.DefaultRequestInfo{
		Url:     urlPath,
		Data:    params,
		Method:  common.GET,
		Headers: headers,
		Client:  client,
	}

	bytes, err := requestInfo.DoRequest()
	if err != nil {
		log.Error("fetch harbor info cause error:" + err.Error())
		return nil
	}

	var appInfos []tagdao.AppInfo
	err = json.Unmarshal(bytes, &appInfos)
	if err != nil {
		log.Error(fmt.Sprintf("harbor info parse error:%v", err.Error()))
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

func FetchAppTags(authInfo, host, repository, appName string) []tagdao.AppTag {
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

	client := common.GetTlsHttpClientInstance()
	tagRequestInfo := common.DefaultRequestInfo{
		Url:     tagUrl,
		Data:    tagParams,
		Method:  common.GET,
		Headers: headers,
		Client:  client,
	}
	bytes, err := tagRequestInfo.DoRequest()

	if err != nil {
		log.Error("fetch harbor info cause error:" + err.Error())
		return nil
	}

	var artifacts []tagdao.Artifacts
	err = json.Unmarshal(bytes, &artifacts)
	if err != nil {
		log.Error("harbor info parse error:" + err.Error())
		return nil
	}

	if artifacts == nil || len(artifacts) <= 0 {
		return nil
	}

	tags := make([]tagdao.AppTag, 0)
	if artifacts != nil && len(artifacts) > 0 {
		for _, v := range artifacts {
			if v.Tags != nil && len(v.Tags) > 0 {
				tags = append(tags, v.Tags[0])
			}
		}
	}
	return tags
}

func FetchAppInfo(appName string) *tagdao.AppInfo {
	return tagdao.FetchAppInfo(appName)
}

func FetchAllImages() ([]tagdao.ImagePath, error) {
	return tagdao.FetchAllImages()
}
