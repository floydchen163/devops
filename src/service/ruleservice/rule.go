package ruleservice

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
	"time"
)

const RuleTab = "deploy_forbidden_rule"

func Add(rule *DeployForbiddenRule) (uint, error) {
	fromDate := rule.FromDate
	endDate := rule.EndDate

	var ruleList []DeployForbiddenRule
	db := service.GetPool().Table(RuleTab)
	db.Where("(from_date <= ? and end_date >= ?) or (from_date <= ? and end_date >= ?)", fromDate, fromDate, endDate, endDate)
	err := db.Find(&ruleList).Error
	if err != nil {
		return 0, err
	}

	if len(ruleList) > 0 {
		return 0, common.OpsError("设置禁止时间重复，请检查！")
	}

	db.Create(rule)
	return rule.Id, nil
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	db := service.GetPool().Table(RuleTab)
	if name != "" {
		db = db.Where("rule_name like ?", name+"%")
	}

	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return nil, err
	}

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	var ruleList []DeployForbiddenRule
	db.Order("id desc")
	err = db.Scopes(service.PaginateHandler(&paginate)).Find(&ruleList).Error
	if err != nil {
		return nil, err
	}

	var deployForbiddenVOList []model.DeployForbiddenVO
	for _, item := range ruleList {
		vo := model.DeployForbiddenVO{
			Id:          item.Id,
			RuleName:    item.RuleName,
			FromDate:    item.FromDate.Format(common.DefaultTimeFormat),
			EndDate:     item.EndDate.Format(common.DefaultTimeFormat),
			GmtModified: item.GmtModified.Format(common.DefaultTimeFormat),
			GmtCreate:   item.GmtCreate.Format(common.DefaultTimeFormat),
		}
		deployForbiddenVOList = append(deployForbiddenVOList, vo)
	}

	paginate.SetList(deployForbiddenVOList)
	return &paginate, nil
}

func IsForbidden() (bool, error) {
	now := time.Now()
	db := service.GetPool().Table(RuleTab)
	db.Where("from_date <= ?  and end_date >= ?", now, now)
	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func Delete(id uint64) (bool, error) {
	db := service.GetPool()
	err := db.Exec("delete from "+RuleTab+" where id=?", id).Error

	if err != nil {
		return false, err
	}
	return true, nil
}
