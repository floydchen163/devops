package form

type SearchForm struct {
	Name          string `json:"name"`
	ServiceLineId uint   `json:"serviceLineId,omitempty"`
	PageNum       int    `json:"pageNum"`
	PageSize      int    `json:"pageSize"`
}

type ForbiddenRuleForm struct {
	RuleName string `json:"ruleName" validate:"required,min=3,max=60"`
	FromDate string `json:"fromDate" validate:"required"`
	EndDate  string `json:"endDate" validate:"required"`
}
