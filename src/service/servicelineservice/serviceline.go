package servicelineservice

import (
	"devops/src/common"
	"devops/src/dao/linedao"
	"devops/src/model"
)

func SearchServiceLines(name string, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := linedao.SearchServiceLines(name, pageNo, pageSize)
	if err != nil {
		return nil, err
	}
	serviceLineList := paginate.List.([]linedao.ServiceLine)
	var serviceLineVoList []model.ServiceLineVO
	for _, item := range serviceLineList {
		vo := model.ServiceLineVO{
			Id:              item.Id,
			ServiceLineName: item.ServiceLineName,
			GmtModified:     item.GmtModified.Format(common.DefaultTimeFormat),
			GmtCreate:       item.GmtCreate.Format(common.DefaultTimeFormat),
		}
		serviceLineVoList = append(serviceLineVoList, vo)
	}

	paginate.SetList(serviceLineVoList)
	return paginate, nil
}
