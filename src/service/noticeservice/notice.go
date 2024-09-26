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
	noticeMap = sync.Map{}
)

func AddMsg(msg MsgVO) bool {
	token := msg.Token
	t, exist := noticeMap.Load(token)
	var l *list.List
	if exist {
		l = t.(*list.List)
		l.PushBack(msg)
		return true
	}
	l = GetList(token)
	l.PushBack(msg)
	return true
}

func GetList(token string) *list.List {
	ln := list.New()
	l, _ := noticeMap.LoadOrStore(token, ln)
	return l.(*list.List)
}

func DoMsg() {
	go doMsg()
}

func doMsg() error {
	for {
		noticeMap.Range(func(key, value any) bool {
			l := value.(*list.List)
			idx := 0
			for {
				el := l.Front()
				if el == nil {
					break
				}

				l.Remove(el)
				msg, ok := el.Value.(MsgVO)
				if !ok {
					continue
				}
				Send(msg)
				idx++
				if idx >= 20 {
					break
				}
			}
			return true
		})

		time.Sleep(time.Minute)
	}
}
