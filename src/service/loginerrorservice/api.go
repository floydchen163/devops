package loginerrorservice

import (
	"devops/src/dao/loginerrordao"
	"time"
)

const LockTime = 10

func IncLoginError(userId uint64, lockFunc func()) (int, error) {
	count, err := loginerrordao.FetchTodayCountByUserId(userId)
	if err != nil {
		return 0, err
	}

	now := time.Now()
	if count == nil {
		count = &loginerrordao.LoginErrorCount{
			UserId:      userId,
			Count:       1,
			LoginTime:   &now,
			GmtCreate:   &now,
			GmtModified: &now,
		}
		_, err = loginerrordao.Add(count)
		if err != nil {
			return 0, err
		}
		return LockTime - 1, nil
	}

	incNum := count.Count + 1
	if incNum >= LockTime {
		lockFunc()
		return 0, nil
	}

	newCount := &loginerrordao.LoginErrorCount{
		UserId:      userId,
		Count:       incNum,
		GmtModified: &now,
	}
	_, err = loginerrordao.Modify(newCount, "count", "gmt_modified")
	if err != nil {
		return 0, err
	}
	return LockTime - incNum, nil
}

func ResetLoginError(userId uint64) (bool, error) {
	return loginerrordao.Delete(userId)
}
