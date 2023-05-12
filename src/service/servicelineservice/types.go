package servicelineservice

import "time"

type ServiceLine struct {
	Id              uint       `gorm:"primary_key;AUTO_INCREMENT" json:"id"`
	ServiceLineName string     `gorm:"varchar(100) not null" json:"serviceLineName"`
	GmtCreate       *time.Time `gorm:"type:datetime not null"`
	GmtModified     *time.Time `gorm:"type:datetime not null"`
}
