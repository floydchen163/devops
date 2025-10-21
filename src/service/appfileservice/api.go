package appfileservice

import (
	"devops/src/dao/appfiledao"
	"devops/src/dao/configdao"
	"devops/src/service/configservice"
)

func GetAppFilesByConfigId(configId uint64) ([]appfiledao.AppFile, error) {
	return appfiledao.GetAppFilesByConfigId(configId)
}

func Delete(ids []uint64) (bool, error) {
	return appfiledao.Delete(ids)
}

func DeleteByAppId(appId uint64) (bool, error) {
	return appfiledao.DeleteByAppId(appId)
}

func Add(appFile *appfiledao.AppFile) (uint64, error) {
	return appfiledao.Add(appFile)
}

func GetAppFilesByAppId(appId uint64) ([]appfiledao.AppFile, error) {
	return appfiledao.GetAppFilesByAppId(appId)
}

func LoadByAppConfigId(appId uint64, mapperFilePath string) (*appfiledao.AppFile, error) {
	return appfiledao.LoadByAppConfigId(appId, mapperFilePath)
}

func GetAppFileInfoByAppId(appId uint64) ([]AppFileConfig, error) {
	appFiles, err := GetAppFilesByAppId(appId)
	if err != nil {
		return nil, err
	}

	if len(appFiles) <= 0 {
		return nil, nil
	}

	var configIds []uint64
	configMap := make(map[uint64]configdao.Config)
	for _, appFile := range appFiles {
		configIds = append(configIds, appFile.ConfigId)
	}

	if len(configIds) > 0 {
		configs, err := configservice.GetConfigByIds(configIds)
		if err == nil && len(configs) > 0 {
			for _, config := range configs {
				configMap[config.Id] = config
			}
		}
	}

	var result []AppFileConfig
	for _, appFile := range appFiles {
		config, exists := configMap[appFile.ConfigId]
		if !exists {
			continue
		}

		result = append(result, AppFileConfig{
			ConfigName:     config.ConfigName,
			ConfigDesc:     config.ConfigDesc,
			MapperFilePath: appFile.MapperFilePath,
			Id:             appFile.Id,
			ConfigId:       appFile.ConfigId,
		})
	}

	return result, nil
}

func GetAppFileMapByAppId(appId uint64) (map[string]configdao.Config, error) {
	result := make(map[string]configdao.Config)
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

	configMap := make(map[uint64]configdao.Config)
	for _, config := range configs {
		configMap[config.Id] = config
	}

	for k, v := range fileMap {
		path := k
		c, exists := configMap[v]
		if !exists {
			continue
		}

		result[path] = c
	}

	return result, nil
}

func LoadById(id uint64) (*appfiledao.AppFile, error) {
	return appfiledao.LoadById(id)
}
