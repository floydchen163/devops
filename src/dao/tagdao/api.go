package tagdao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
	"devops/src/logger"
	"encoding/json"
)

const (
	ImageInfoTable string = "app_image_info"
)

var (
	log = logger.GetInstance()
)

func AddTags(info []AppImageInfo) (bool, error) {
	db := commondao.GetPool().Table(ImageInfoTable)
	err := db.CreateInBatches(info, len(info)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func DelTags(info []AppImageInfo) (bool, error) {
	db := commondao.GetPool().Table(ImageInfoTable)
	err := db.Delete(info).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func GetAppTags(name string) ([]ImageTag, error) {
	db := commondao.GetPool().Table(ImageInfoTable)
	var info AppImageInfo
	err := db.Where("name=?", name).Find(&info).Error
	if err != nil {
		return nil, err
	}

	if info == (AppImageInfo{}) {
		return nil, common.OpsError(name + " not found record")
	}

	tagInfo := info.Tags
	if tagInfo == "" {
		return nil, common.OpsError(name + " tags为空，请检查")
	}

	var tags []ImageTag
	err = json.Unmarshal([]byte(tagInfo), &tags)
	if err != nil {
		return nil, err
	}

	return tags, nil
}

func FetchAllAppInfoMap() (map[string]uint, error) {
	imagePaths, err := FetchAllImages()
	if err != nil {
		return nil, err
	}

	resultMap := make(map[string]uint)

	for _, e := range imagePaths {
		resultMap[e.Name] = e.Id
	}

	return resultMap, nil
}

func FetchAppInfo(appName string) *AppInfo {
	appImageInfo := AppImageInfo{}
	database := commondao.GetPool().Table(ImageInfoTable)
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

func UpdateAppImageInfoByName(name string, info AppImageInfo) error {
	db := commondao.GetPool().Table(ImageInfoTable)
	err := db.Where("name=?", name).Updates(map[string]interface{}{
		"tags":         info.Tags,
		"gmt_modified": info.GmtModified,
	}).Error
	return err
}

func CreateAppImageInfo(info AppImageInfo) error {
	db := commondao.GetPool().Table(ImageInfoTable)
	err := db.Create(&info).Error
	return err
}

func FetchAllImages() ([]ImagePath, error) {
	db := commondao.GetPool()
	table := db.Table(ImageInfoTable)
	var appInfos []ImagePath
	err := table.Select("id", "name").Find(&appInfos).Error
	if err != nil {
		return nil, err
	}
	return appInfos, nil
}
