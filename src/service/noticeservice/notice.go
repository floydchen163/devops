package noticeservice

import (
	"container/list"
	"sync"
	"time"
)

type MsgVO struct {
	Title string
	// 消息
	Msg string
	//钉钉token
	Token string
	//接收者
	Receivers []string
}

var (
	noticeMap = make(map[string]*list.List, 0)
	lock      sync.Mutex
)

func AddMsg(msg MsgVO) bool {
	token := msg.Token
	l, exist := noticeMap[token]
	if exist {
		l.PushBack(msg)
		return true
	}
	l = GetList(token)
	l.PushBack(msg)
	return true
}

func GetList(token string) *list.List {
	l, exist := noticeMap[token]
	if exist {
		return l
	}

	lock.Lock()
	defer lock.Unlock()
	l, exist = noticeMap[token]
	if exist {
		return l
	}
	l = list.New()
	noticeMap[token] = l
	return l
}

func DoMsg() {
	go doMsg()
}

func doMsg() error {
	for {
		if len(noticeMap) > 0 {
			for k, _ := range noticeMap {
				token := k
				l := GetList(token)
				idx := 0
				for {
					el := l.Front()
					if el == nil {
						break
					}

					l.Remove(el)
					msg := el.Value.(MsgVO)
					Send(msg)
					idx++
					if idx >= 20 {
						break
					}
				}
			}
		}
		time.Sleep(time.Minute)
	}
}
