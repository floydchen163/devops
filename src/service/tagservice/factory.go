package tagservice

import (
	"devops/src/dao/tagdao"
)

func CreateOperator(user, password, host string) Operator {
	var operator Operator
	operator = &HarborOperator{
		User:     user,
		Password: password,
		Host:     host,
	}
	return operator
}

type HarborOperator struct {
	User     string
	Password string
	Host     string
}

func (o *HarborOperator) GetImageInfos(repos []string) ([]tagdao.AppInfo, error) {
	user := o.User
	password := o.Password
	host := o.Host

	var appInfos []tagdao.AppInfo
	for _, rep := range repos {
		infos := fetchDockerImages(user, password, host, rep)
		if infos != nil && len(infos) > 0 {
			appInfos = append(appInfos, infos...)
		}
	}

	return appInfos, nil
}
