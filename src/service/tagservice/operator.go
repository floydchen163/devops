package tagservice

import "devops/src/dao/tagdao"

type Operator interface {

	/**
	* 获取所有镜像信息
	 */
	GetImageInfos(repos []string) ([]tagdao.AppInfo, error)
}
