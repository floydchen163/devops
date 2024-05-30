package tagservice

import (
	"devops/src/common"
	"devops/src/dao/tagdao"
	"devops/src/logger"
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"
)

const (
	ImageAppUrlFormat             string = "%s/api/v2.0/projects/%s/repositories"
	ImageTagUrlFormat             string = "%s/api/v2.0/projects/%s/repositories/%s/artifacts"
	dockerRegistryReposPathFormat        = "%s/v2/_catalog"
	dockerTagPathFormat                  = "%s/v2/%s/tags/list"
)

var (
	log = logger.GetInstance()
)

func CreateOperator(isHarbor bool, user, password, host string) Operator {
	var operator Operator
	if isHarbor {
		operator = &HarborOperator{
			User:     user,
			Password: password,
			Host:     host,
		}
	} else {
		operator = &DockerRegistryOperator{
			User:     user,
			Password: password,
			Host:     host,
		}
	}

	return operator
}

type HarborOperator struct {
	User     string
	Password string
	Host     string
}

func (o *HarborOperator) GetImageInfos(repos []string) ([]tagdao.AppInfo, error) {
	var appInfos []tagdao.AppInfo
	for _, rep := range repos {
		infos := o.fetchDockerImages(rep)
		if infos != nil && len(infos) > 0 {
			appInfos = append(appInfos, infos...)
		}
	}

	return appInfos, nil
}

func (o *HarborOperator) fetchDockerImages(repository string) []tagdao.AppInfo {
	user := o.User
	host := o.Host
	password := o.Password
	log := logger.GetInstance()
	urlPath := fmt.Sprintf(ImageAppUrlFormat, host, repository)
	params := make(map[string]string)
	params["page"] = "1"
	params["page_size"] = common.DefaultOnePageSize

	authInfo := common.AuthorizationHeader(user, password)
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
		limiter := common.NewLimit(20)
		for i, v := range appInfos {
			// 解决 artifacts带url特殊符号问题，比如 fhl/prod/track
			shortName := url.QueryEscape(url.QueryEscape(v.GetShortName()))
			idx := i
			limiter.Run(func() {
				defer wg.Done()
				appTags := FetchAppTags(authInfo, host, repository, shortName)
				if appTags != nil {
					appInfos[idx].Tags = appTags
				}
			})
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
		log.Error(fmt.Sprintf("fetch harbor url[%s] cause error%v", tagUrl, err.Error()))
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

type DockerRegistryOperator struct {
	User     string
	Password string
	Host     string
}

func (o *DockerRegistryOperator) GetImageInfos(repos []string) ([]tagdao.AppInfo, error) {
	return o.fetchDockerImages(), nil
}

func (o *DockerRegistryOperator) fetchDockerImages() []tagdao.AppInfo {
	user := o.User
	password := o.Password
	host := o.Host
	authInfo := common.AuthorizationHeader(user, password)
	headers := make(map[string]string)
	headers[common.AUTHORIZATION] = authInfo

	uri := fmt.Sprintf(dockerRegistryReposPathFormat, "http://"+host)
	client := common.GetHttpClientInstance()
	imageRequest := common.DefaultRequestInfo{
		Url:     uri,
		Method:  common.GET,
		Headers: headers,
		Client:  client,
	}
	bytes, err := imageRequest.DoRequest()

	if err != nil {
		log.Error(fmt.Sprintf("fetch docker registry info cause error:%v", err.Error()))
		return nil
	}

	var imageRepos RegistryImageRepos
	err = json.Unmarshal(bytes, &imageRepos)
	if err != nil {
		log.Error(fmt.Sprintf("parse docker registry info cause error:%v", err.Error()))
		return nil
	}

	repos := imageRepos.Repositories
	if len(repos) <= 0 {
		log.Info("docker registry info is empty, skip")
		return nil
	}

	imageInfos, err := FetchAllImages()
	if err != nil {
		return nil
	}
	var maxId uint = 1
	var imageMap = make(map[string]uint)
	if imageInfos != nil && len(imageInfos) > 0 {
		for _, e := range imageInfos {
			if e.Id > maxId {
				maxId = e.Id
			}
			imageMap[e.Name] = e.Id
		}
	}

	var result []tagdao.AppInfo
	t0 := time.Now()
	for _, item := range repos {
		id, ok := imageMap[item]
		if !ok {
			id = maxId
			maxId = maxId + 1
		}
		appInfo := tagdao.AppInfo{
			Id:         id,
			Name:       item,
			ShortName:  item,
			CreateTime: &t0,
			UpdateTime: &t0,
		}
		result = append(result, appInfo)
	}

	var wg sync.WaitGroup
	num := len(repos)
	wg.Add(num)
	limiter := common.NewLimit(10)
	for i := 0; i < num; i++ {
		idx := i
		limiter.Run(func() {
			defer wg.Done()
			fmt.Println(fmt.Sprintf("bb----idx:%d", idx))
			appTags := fetchDockerRegistryTags(authInfo, host, repos[idx])
			if appTags != nil {
				result[idx].Tags = appTags
			}
		})
	}

	wg.Wait()
	log.Info("all fetch  spent time:" + time.Now().Sub(t0).String())
	return result
}

func fetchDockerRegistryTags(authInfo, host, repository string) []tagdao.AppTag {
	headers := make(map[string]string)
	headers[common.AUTHORIZATION] = authInfo

	uri := fmt.Sprintf(dockerTagPathFormat, "http://"+host, repository)
	client := common.GetHttpClientInstance()
	tagRequestInfo := common.DefaultRequestInfo{
		Url:     uri,
		Method:  common.GET,
		Headers: headers,
		Client:  client,
	}
	bytes, err := tagRequestInfo.DoRequest()

	var tagRepos RegistryTagRepos
	err = json.Unmarshal(bytes, &tagRepos)
	if err != nil {
		log.Error(fmt.Sprintf("fetch docker registry tag info cause error:%v", err.Error()))
		return nil
	}

	tags := tagRepos.Tags
	if len(tags) <= 0 {
		return nil
	}

	var result []tagdao.AppTag

	now := time.Now()
	for i := len(tags) - 1; i >= 0; i-- {
		p := now.Add(-72 * time.Hour).Add(time.Duration(i) * time.Second)
		appTag := tagdao.AppTag{
			Id:         uint(i + 1),
			ArtifactId: uint(i + 1),
			Name:       tags[i],
			PullTime:   &now,
			PushTime:   &p,
		}
		result = append(result, appTag)
	}

	return result
}

type RegistryImageRepos struct {
	Repositories []string
}

type RegistryTagRepos struct {
	Name string
	Tags []string
}
