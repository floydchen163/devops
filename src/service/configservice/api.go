package configservice

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/appfiledao"
	"devops/src/dao/configdao"
)

func GetConfig(name string) (*configdao.Config, error) {
	return configdao.LoadByName(name)
}

func GetConfigById(id uint64) (*configdao.Config, error) {
	return configdao.LoadById(id)
}

func GetConfigByIds(ids []uint64) ([]configdao.Config, error) {
	return configdao.LoadByIds(ids)
}

func GetConfigs(name string, pageNo, pageSize int) (*common.Paginate, error) {
	return configdao.Search(name, pageNo, pageSize)
}

func AddConfig(config *configdao.Config) (uint64, error) {
	return configdao.Add(config)
}

func UpdateConfig(config *configdao.Config, selects ...string) (bool, error) {
	return configdao.Update(config, selects...)
}

func DeleteConfig(id uint64) (bool, error) {
	appFiles, err := appfiledao.GetAppFilesByConfigId(id)
	if err != nil {
		return false, err
	}
	if len(appFiles) > 0 {
		return false, common.OpsError("当前配置项被应用引用，无法删除")
	}
	return configdao.Delete(id)
}

func GetAllConfig() ([]configdao.Config, error) {
	return configdao.GetAllConfig()
}

func FetchRelationApps(configId uint64) ([]appdao.App, error) {
	appIds, err := appfiledao.GetAppIdsByConfigId(configId)
	if err != nil {
		return nil, err
	}

	if len(appIds) <= 0 {
		return nil, nil
	}

	return appdao.GetAppsByIds(appIds)
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := configdao.Search(name, pageNo, pageSize)
	if err != nil {
		return nil, err
	}

	configList := paginate.List.([]configdao.Config)
	var resultList []ConfigVO
	if len(configList) <= 0 {
		paginate.SetList(resultList)
		return paginate, nil
	}

	for _, config := range configList {
		resultList = append(resultList, ConfigVO{
			Id:          config.Id,
			ConfigName:  config.ConfigName,
			ConfigDesc:  config.ConfigDesc,
			Content:     config.Content,
			IsParseVals: config.IsParseVals,
			GmtModified: config.GmtModified.Format(common.DefaultMillTimeFormat),
		})
	}

	paginate.SetList(resultList)
	return paginate, nil
}
