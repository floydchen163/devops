package loginerrordao

import "time"

type LoginErrorCount struct {
	Id          uint64     `json:"id"`
	UserId      uint64     `json:"userId"`
	Count       int        `json:"count"`
	LoginTime   *time.Time `json:"loginTime"`
	GmtCreate   *time.Time `json:"gmtCreate"`
	GmtModified *time.Time `json:"gmtModified"`
}
