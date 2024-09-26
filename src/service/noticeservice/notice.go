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

type SyncList struct {
	*list.List
	*sync.Mutex
}

func (l *SyncList) PushBack(v any) *list.Element {
	l.Lock()
	defer l.Unlock()
	return l.List.PushBack(v)
}
func (l *SyncList) Front() *list.Element {
	l.Lock()
	defer l.Unlock()
	return l.List.Front()
}

func (l *SyncList) Remove(e *list.Element) any {
	l.Lock()
	defer l.Unlock()
	return l.List.Remove(e)
}

var (
	noticeMap = sync.Map{}
)

func AddMsg(msg MsgVO) bool {
	token := msg.Token
	t, exist := noticeMap.Load(token)
	var l *SyncList
	if exist {
		l = t.(*SyncList)
		l.PushBack(msg)
		return true
	}
	l = GetList(token)
	l.PushBack(msg)
	return true
}

func GetList(token string) *SyncList {
	ln := &SyncList{
		List:  list.New(),
		Mutex: new(sync.Mutex),
	}
	l, _ := noticeMap.LoadOrStore(token, ln)
	return l.(*SyncList)
}

func DoMsg() {
	go doMsg()
}

func doMsg() error {
	for {
		noticeMap.Range(func(key, value any) bool {
			l, success := value.(*SyncList)
			if !success {
				return true
			}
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
