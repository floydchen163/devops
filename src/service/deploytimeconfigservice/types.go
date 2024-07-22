package deploytimeconfigservice

type LineDeployTimeConfigVO struct {
	LineId      uint64 `json:"lineId"`
	FromTime    string `json:"fromTime"`
	ToTime      string `json:"toTime"`
	WeekDay     int    `json:"weekDay"`
	Id          uint64 `json:"id,omitempty"`
	GmtModified string `json:"gmtModified,omitempty"`
}
