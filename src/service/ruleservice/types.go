package ruleservice

type DeployForbiddenVO struct {
	Id          uint   `json:"id"`
	RuleName    string `json:"ruleName"`
	FromDate    string `json:"fromDate"`
	EndDate     string `json:"endDate"`
	GmtCreate   string `json:"gmtCreate"`
	GmtModified string `json:"gmtModified"`
}
