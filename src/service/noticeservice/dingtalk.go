package noticeservice

import (
	"devops/src/logger"
	"fmt"
	"github.com/blinkbean/dingtalk"
	"sync"
)

var (
	dingMap  = make(map[string]*dingtalk.DingTalk)
	dingLock sync.Mutex
	log      = logger.GetInstance()
)

func GetDingTalkClient(token string) *dingtalk.DingTalk {
	cli, exists := dingMap[token]
	if exists {
		return cli
	}
	dingLock.Lock()
	defer dingLock.Unlock()
	cli, exists = dingMap[token]
	if exists {
		return cli
	}
	cli = dingtalk.InitDingTalk([]string{token}, ".")
	return cli
}

func RemoveDingTalkClient(token string) {
	_, exists := dingMap[token]
	if !exists {
		return
	}
	dingLock.Lock()
	defer dingLock.Unlock()
	_, exists = dingMap[token]
	if !exists {
		return
	}
	delete(dingMap, token)
}

// 发送钉钉
func Send(msg MsgVO) bool {
	cli := GetDingTalkClient(msg.Token)
	title := msg.Title
	text := msg.Msg
	receivers := msg.Receivers
	if len(receivers) > 0 {
		at := dingtalk.WithAtMobiles(receivers)
		err := cli.SendMarkDownMessage(title, text, at)
		if err != nil {
			log.Error(fmt.Sprintf("send msg cause error:%v", err))
		}
	} else {
		err := cli.SendMarkDownMessage(title, text)
		if err != nil {
			log.Error(fmt.Sprintf("send msg cause error:%v", err))
		}
	}
	return true
}
