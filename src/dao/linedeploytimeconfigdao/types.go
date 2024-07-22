package linedeploytimeconfigdao

import "time"

type LineDeployTimeConfig struct {
	Id          uint64     `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	LineId      uint64     `gorm:"column:line_id"`
	FromTime    string     `gorm:"column:from_time"`
	ToTime      string     `gorm:"column:to_time"`
	WeekDay     int        `gorm:"column:week_day"`
	GmtCreate   *time.Time `gorm:"column:gmt_create"`
	GmtModified *time.Time `gorm:"column:gmt_modified"`
}

func (dtc *LineDeployTimeConfig) HasCrossTime(weekday int, fromTime, toTime string) bool {
	if fromTime == "" || toTime == "" {
		return false
	}
	if fromTime > toTime {
		return false
	}

	if dtc.FromTime > dtc.ToTime {
		return false
	}
	return dtc.WeekDay == weekday && toTime >= dtc.FromTime && dtc.ToTime >= fromTime
}
