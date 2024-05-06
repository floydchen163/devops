package linenode

import "time"

type LineNode struct {
	Id          uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	LineId      uint       `gorm:"type:int(11) not null" json:"lineId"`
	NodeId      uint       `gorm:"type:int(11) not null" json:"nodeId"`
	GmtCreate   *time.Time `gorm:"type:datetime not null" json:"gmtCreate"`
	GmtModified *time.Time `gorm:"type:datetime not null" json:"gmtModified"`
}
