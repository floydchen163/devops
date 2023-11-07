package form

type ScaleAppForm struct {
	AppName  string `json:"appName" validate:"required"`
	Replicas string `json:"replicas" validate:"required"`
}

type SearchForm struct {
	Name     string `json:"name"`
	PageNum  int    `json:"pageNum"`
	PageSize int    `json:"pageSize"`
}

type ForbiddenRuleForm struct {
	RuleName string `json:"ruleName" validate:"required,min=3,max=60"`
	FromDate string `json:"fromDate" validate:"required"`
	EndDate  string `json:"endDate" validate:"required"`
}
