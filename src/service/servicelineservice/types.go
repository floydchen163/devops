package servicelineservice

type ServiceLineVO struct {
	Id              uint   `json:"id"`
	ServiceLineName string `json:"serviceLineName"`
	GmtCreate       string `json:"gmtCreate"`
	GmtModified     string `json:"gmtModified"`
}
