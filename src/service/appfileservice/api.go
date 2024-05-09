package appfileservice

import (
	"devops/src/dao/appfiledao"
	"devops/src/service/configservice"
)

func GetAppFilesByConfigId(configId uint64) ([]appfiledao.AppFile, error) {
	return appfiledao.GetAppFilesByConfigId(configId)
}

func Delete(ids []uint64) (bool, error) {
	return appfiledao.Delete(ids)
}

func Add(appFile *appfiledao.AppFile) (uint64, error) {
	return appfiledao.Add(appFile)
}

func GetAppFilesByAppId(appId uint64) ([]appfiledao.AppFile, error) {
	return appfiledao.GetAppFilesByAppId(appId)
}

func GetAppFileMapByAppId(appId uint64) (map[string]string, error) {
	result := make(map[string]string)
	appFiles, err := GetAppFilesByAppId(appId)
	if err != nil {
		return result, err
	}

	if len(appFiles) <= 0 {
		return result, nil
	}

	var configIds []uint64
	fileMap := make(map[string]uint64)
	for _, appFile := range appFiles {
		configIds = append(configIds, appFile.ConfigId)
		fileMap[appFile.MapperFilePath] = appFile.ConfigId
	}

	configs, err := configservice.GetConfigByIds(configIds)
	if err != nil {
		return result, err
	}

	if len(configs) <= 0 {
		return result, nil
	}

	configMap := make(map[uint64]string)
	for _, config := range configs {
		configMap[config.Id] = config.Content
	}

	for k, v := range fileMap {
		path := k
		content, exists := configMap[v]
		if !exists {
			continue
		}

		result[path] = content
	}

	return result, nil
}
