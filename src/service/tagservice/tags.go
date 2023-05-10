package tagservice

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
	"encoding/json"
	"time"
)

const (
	ImageInfoTable string = "app_image_info"
)

type ImageTag struct {
	Id         uint   `json:"id"`
	ArtifactId uint   `json:"artifact_id"`
	Name       string `json:"name"`
	PullTime *time.Time `json:"pull_time"`
	PushTime *time.Time `json:"push_time"`
}

func AddTags(info []model.AppImageInfo) (bool, error) {
	db := service.GetPool().Table(ImageInfoTable)
	err := db.CreateInBatches(info, len(info)).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func DelTags(info []model.AppImageInfo) (bool, error) {
	db := service.GetPool().Table(ImageInfoTable)
	err := db.Delete(info).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func GetAppTags(name string) ([]ImageTag, error) {
	db := service.GetPool().Table(ImageInfoTable)
	var info model.AppImageInfo
	err := db.Where("name=?", name).Find(&info).Error
	if err != nil {
		return nil, err
	}

	if info == (model.AppImageInfo{}) {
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
