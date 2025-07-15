package appfiledao

import (
	"devops/src/dao/commondao"
)

const AppFileTab = "app_copy_file"

func Add(appFile *AppFile) (uint64, error) {
	db := commondao.GetPool().Table(AppFileTab)
	err := db.Create(appFile).Error
	if err != nil {
		return 0, err
	}
	return appFile.Id, nil
}

func Delete(ids []uint64) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+AppFileTab+" where id in ?", ids).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func DeleteByAppId(appId uint64) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+AppFileTab+" where app_id=?", appId).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func BatchAdd(appFiles []AppFile) (int64, error) {
	db := commondao.GetPool().Table(AppFileTab)
	records := db.CreateInBatches(appFiles, len(appFiles))
	err := records.Error
	if err != nil {
		return 0, err
	}
	return records.RowsAffected, nil
}

func GetAppFilesByAppId(appId uint64) ([]AppFile, error) {
	db := commondao.GetPool().Table(AppFileTab)
	var appFiles []AppFile
	records := db.Where("app_id = ?", appId).Find(&appFiles)
	err := records.Error
	if err != nil {
		return nil, err
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return appFiles, nil
}

func LoadByAppConfigId(appId uint64, mapperFilePath string) (*AppFile, error) {
	db := commondao.GetPool().Table(AppFileTab)
	var appFile AppFile
	records := db.Where("app_id = ? and mapper_file_path = ?", appId, mapperFilePath).Find(&appFile)
	err := records.Error
	if err != nil {
		return nil, err
	}
	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return &appFile, nil
}

func LoadById(id uint64) (*AppFile, error) {
	db := commondao.GetPool().Table(AppFileTab)
	var appFile AppFile
	records := db.Where("id = ?", id).First(&appFile)
	err := records.Error
	if err != nil {
		return nil, err
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return &appFile, nil
}

func GetAppFilesByConfigId(configId uint64) ([]AppFile, error) {
	db := commondao.GetPool().Table(AppFileTab)
	var appFiles []AppFile
	records := db.Where("config_id = ?", configId).Find(&appFiles)
	err := records.Error
	if err != nil {
		return nil, err
	}

	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return appFiles, nil
}

func GetAppIdsByConfigId(configId uint64) ([]uint64, error) {
	db := commondao.GetPool().Table(AppFileTab)
	var appIds []uint64
	records := db.Model(&AppFile{}).Select("app_id").Where("config_id = ?", configId).Find(&appIds)
	err := records.Error
	if err != nil {
		return nil, err
	}
	if records.RowsAffected <= 0 {
		return nil, nil
	}
	return appIds, nil
}
