package common

type Glimit struct {
	n int
	c chan struct{}
}

func NewLimit(n int) *Glimit {
	return &Glimit{
		n: n,
		c: make(chan struct{}, n),
	}
}

func (g *Glimit) Run(f func()) {
	g.c <- struct{}{}
	go func() {
		f()
		<-g.c
	}()
}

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

	if pageSize > 2000 {
		pageSize = 2000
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
