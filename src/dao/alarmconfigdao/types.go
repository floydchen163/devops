package alarmconfigdao

import (
	"math/rand"
	"strings"
	"time"
)

type AlarmConfig struct {
	Id          uint
	AppName     string
	Enable      bool
	AlarmToken  string
	Receivers   string
	Restart     bool
	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (config *AlarmConfig) GetRandToken() string {
	list := config.GetTokenList()
	token := list[rand.Intn(len(list))]
	return token
}

func (config *AlarmConfig) GetTokenList() []string {
	alarmToken := config.AlarmToken
	if strings.Trim(alarmToken, " ") == "" {
		return nil
	}
	return strings.Split(alarmToken, ",")
}

func (config *AlarmConfig) SetTokenList(tokenList []string) bool {
	if len(tokenList) <= 0 {
		return true
	}

	buf := strings.Builder{}
	for _, e := range tokenList {
		buf.WriteString(e)
		buf.WriteString(",")
	}

	token := buf.String()
	config.AlarmToken = token[:len(token)-1]
	return true
}

func (config *AlarmConfig) GetReceiverList() []string {
	receivers := config.Receivers
	if strings.Trim(receivers, " ") == "" {
		return nil
	}

	var result []string
	list := strings.Split(receivers, ",")
	for _, item := range list {
		e := strings.Trim(item, " ")
		if e != "" {
			result = append(result, e)
		}
	}

	return result
}
