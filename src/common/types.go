package common

type Resp struct {
	Data    interface{} `json:"data"`
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Success bool        `json:"success"`
}

type Paginate struct {
	PageNum  int         `json:"pageNum"`
	PageSize int         `json:"pageSize"`
	Total    int         `json:"total"`
	List     interface{} `json:"list"`
}

func (p *Paginate) GetOffset() int {
	page := p.PageNum
	pageSize := p.PageSize
	total := p.Total

	if page <= 0 {
		page = 1
		p.PageNum = page
	}

	if pageSize <= 0 {
		pageSize = 10
		p.PageSize = pageSize
	}

	if pageSize > 100 {
		pageSize = 100
		p.PageSize = pageSize
	}

	maxPage := total / pageSize
	if total%pageSize != 0 {
		maxPage++
	}

	if page >= maxPage {
		page = maxPage
		p.PageNum = maxPage
	}

	offset := (page - 1) * pageSize
	return offset
}

func (p *Paginate) SetList(list interface{}) {
	p.List = list
}
