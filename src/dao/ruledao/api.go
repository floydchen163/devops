package ruledao

import (
	"devops/src/common"
	"devops/src/dao/commondao"
	"time"
)

const RuleTab = "deploy_forbidden_rule"

func Add(rule *DeployForbiddenRule) (uint, error) {
	fromDate := rule.FromDate
	endDate := rule.EndDate

	var ruleList []DeployForbiddenRule
	db := commondao.GetPool().Table(RuleTab)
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
	db := commondao.GetPool().Table(RuleTab)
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
	err = db.Scopes(commondao.PaginateHandler(&paginate)).Find(&ruleList).Error
	if err != nil {
		return nil, err
	}

	paginate.SetList(ruleList)
	return &paginate, nil
}

func IsForbidden() (bool, error) {
	now := time.Now()
	db := commondao.GetPool().Table(RuleTab)
	db.Where("from_date <= ?  and end_date >= ?", now, now)
	var count int64
	err := db.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func Delete(id uint64) (bool, error) {
	db := commondao.GetPool()
	err := db.Exec("delete from "+RuleTab+" where id=?", id).Error

	if err != nil {
		return false, err
	}
	return true, nil
}
