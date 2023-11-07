package ruleservice

import (
	"devops/src/common"
	"devops/src/dao/ruledao"
	"devops/src/model"
)

const RuleTab = "deploy_forbidden_rule"

func Add(rule *ruledao.DeployForbiddenRule) (uint, error) {
	return ruledao.Add(rule)
}

func Search(name string, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := ruledao.Search(name, pageNo, pageSize)
	if err != nil {
		return nil, err
	}
	ruleList := paginate.List.([]ruledao.DeployForbiddenRule)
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
	return paginate, nil
}

func IsForbidden() (bool, error) {
	return ruledao.IsForbidden()
}

func Delete(id uint64) (bool, error) {
	return ruledao.Delete(id)
}
