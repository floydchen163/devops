package servicelineservice

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
)

const ServiceLineTab = "service_line"

func AddServiceLine(serviceLine *ServiceLine) (uint, error) {
	db := service.GetPool().Table(ServiceLineTab)
	err := db.Create(serviceLine).Error
	if err != nil {
		return 0, err
	}
	return serviceLine.Id, nil
}

func CountByName(name string) (int, error) {
	var count int64
	db := service.GetPool().Table(ServiceLineTab)
	err := db.Where("service_line_name=?", name).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func LoadById(id uint) (*ServiceLine, error) {
	db := service.GetPool().Table(ServiceLineTab)
	var line ServiceLine
	err := db.Where("id=?", id).Find(&line).Error
	if err != nil {
		return nil, err
	}
	return &line, nil
}

func DelServiceLine(id uint) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from "+ServiceLineTab+" where id=?", id).Error

	if err != nil {
		return false, err
	}
	return true, nil
}

func ModifiedServiceLine(line *ServiceLine) (bool, error) {
	db := service.GetPool().Table(ServiceLineTab)
	err := db.Where("id=?", line.Id).UpdateColumns(line).Error
	if err != nil {
		return false, err
	}

	return true, nil
}

func LoadByIds(ids []uint) (map[uint]ServiceLine, error) {
	var result []ServiceLine
	db := service.GetPool().Table(ServiceLineTab)
	err := db.Where("id in ?", ids).Find(&result).Error
	if err != nil {
		return nil, err
	}

	var resultMap = make(map[uint]ServiceLine, len(result))
	if len(result) <= 0 {
		return resultMap, nil
	}

	for _, item := range result {
		resultMap[item.Id] = item
	}

	return resultMap, nil
}

func SearchServiceLines(name string, pageNo, pageSize int) (*common.Paginate, error) {
	db := service.GetPool().Table(ServiceLineTab)
	var count int64
	if name != "" {
		db = db.Where("service_line_name like ?", name+"%")
	}
	err := db.Count(&count).Error
	if err != nil {
		return nil, err
	}

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var serviceLineList []ServiceLine
	db.Order("id desc")
	err = db.Scopes(service.PaginateHandler(&paginate)).Find(&serviceLineList).Error
	if err != nil {
		return nil, err
	}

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
	return &paginate, nil
}
