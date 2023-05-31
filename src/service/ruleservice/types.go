package ruleservice

import "time"

type ForbiddenRule interface {
	IsForbidden() bool
}

type DeployForbiddenRule struct {
	Id uint

	RuleName string

	//开始时间
	FromDate *time.Time

	//结束时间
	EndDate *time.Time

	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (rule *DeployForbiddenRule) IsForbidden() bool {
	now := time.Now()
	fromDate := rule.FromDate
	endDate := rule.EndDate
	return now.After(*fromDate) && now.Before(*endDate)
}
