package servicelineservice

import (
	"devops/src/common"
	"devops/src/dao/linedao"
	"devops/src/dao/linenode"
	"devops/src/dao/nodedao"
)

func SearchServiceLines(name string, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := linedao.SearchServiceLines(name, pageNo, pageSize)
	if err != nil {
		return nil, err
	}
	serviceLineList := paginate.List.([]linedao.ServiceLine)
	var serviceLineVoList []ServiceLineVO
	for _, item := range serviceLineList {
		vo := ServiceLineVO{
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

func GetNodesByLineId(id uint) ([]nodedao.Node, error) {
	nodeIds, err := linenode.FetchNodeIdsByLineId(id)
	if err != nil {
		return nil, err
	}
	nodes, err := nodedao.FetchNodesByIds(nodeIds)
	if err != nil {
		return nil, err
	}
	return nodes, nil
}
