package appfileservice

import "devops/src/dao/appfiledao"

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
