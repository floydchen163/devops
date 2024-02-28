package tagservice

import (
	"devops/src/dao/tagdao"
)

func AddTags(info []tagdao.AppImageInfo) (bool, error) {
	return tagdao.AddTags(info)
}

func DelTags(info []tagdao.AppImageInfo) (bool, error) {
	return tagdao.DelTags(info)
}

func GetAppTags(name string) ([]tagdao.ImageTag, error) {
	return tagdao.GetAppTags(name)
}

func GetImageRepoMap(repos []string) (map[string]uint, error) {
	return tagdao.FetchAllAppInfoMap()
}
