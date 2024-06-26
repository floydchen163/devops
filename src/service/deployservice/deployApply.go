package deployservice

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/deploydao"
	"devops/src/dao/userdao"
	"devops/src/dao/userroledao"
	"devops/src/logger"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice"
	"devops/src/service/noticeservice"
	"devops/src/service/userservice"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron"
	"math/rand"
	"strconv"
	"sync"
	"time"
)

var (
	appDeployCounterMap = sync.Map{}
)

func SearchUserDeploys(ext userroledao.UserRoleExt, appName string, statusList []common.DeployStatus, fromDate, endDate *time.Time, pageNo, pageSize int) (*common.Paginate, error) {
	paginate, err := deploydao.SearchUserDeploys(ext, appName, statusList, fromDate, endDate, pageNo, pageSize)
	deployList := paginate.List.([]deploydao.DeployApply)
	var resultList []DeployVO
	if len(deployList) <= 0 {
		paginate.SetList(resultList)
		return paginate, nil
	}

	var userIds []uint
	for _, item := range deployList {
		applyId := item.ApplyId
		userIds = append(userIds, applyId)
		approvalId := item.OperatorId
		if approvalId != 0 {
			userIds = append(userIds, approvalId)
		}
	}

	users, err := userservice.GetUserList(userIds)
	userMap := make(map[uint]userdao.User)
	if err == nil {
		for _, item := range users {
			userMap[item.Id] = item
		}
	}

	for _, item := range deployList {
		appName := item.AppName
		user, exist := userMap[item.ApplyId]
		var showName = ""
		if exist {
			showName = user.GetNickName()
		}

		var approvalName = ""
		if item.OperatorId != 0 {
			operater, exist := userMap[item.OperatorId]
			if exist {
				approvalName = operater.GetNickName()
			}
		}

		rejectReason := item.RejectReason
		reason := ""
		if rejectReason.Valid {
			reason = rejectReason.String
		}

		deploy := DeployVO{
			Id:                  item.Id,
			AppName:             appName,
			ImageVersion:        item.ImageVersion,
			Replicas:            item.Replicas,
			ApplyId:             item.ApplyId,
			Description:         item.Description,
			Status:              item.Status,
			StatusShow:          common.GetDeployStatusShow(item.Status),
			OperatorId:          item.OperatorId,
			PublishTime:         item.PublishTime,
			GmtCreate:           item.GmtCreate,
			GmtModified:         item.GmtModified,
			CurrentReplicas:     item.FromReplicas,
			CurrentImageVersion: item.FromImageVersion,
			LastModified:        item.GmtModified.Format(common.DefaultTimeFormat),
			ApplyName:           showName,
			RejectReason:        reason,
			ApprovalName:        approvalName,
			Resources:           item.Resources,
		}
		resultList = append(resultList, deploy)
	}

	paginate.SetList(resultList)
	return paginate, nil
}

func CloseDeploy(id uint64) (bool, error) {
	applyInfo, err := deploydao.LoadById(id)
	if err != nil {
		return false, err
	}

	if applyInfo.IsApply() {
		deploydao.DeleteDeployRecord(id)
		return true, nil
	}

	if applyInfo.IsApprove() {
		now := time.Now()
		deploy := deploydao.DeployApply{
			Id:          uint(id),
			Status:      common.Cancel,
			GmtModified: &now,
		}

		return deploydao.ModifyDeployInfo(&deploy)
	}

	return true, nil
}

func CronProcessApproveStatus() {
	log := logger.GetInstance()
	c := cron.New()
	spec := "0 30 0 * * ?"
	err := c.AddFunc(spec, func() {
		processApproveStatus()
	})
	if err != nil {
		log.Errorf("AddFunc error : %v", err)
		return
	}
	c.Start()
}

func processApproveStatus() {
	log := logger.GetInstance()
	ext := userroledao.UserRoleExt{
		UserId:   0,
		RoleId:   1,
		RoleName: common.DefaultAdmin,
	}

	statusList := []common.DeployStatus{common.Approve}
	now := time.Now()
	oneYearBefore := now.AddDate(-1, 0, 0)
	sevenDayBefore := now.AddDate(0, 0, -7)
	paginate, err := SearchUserDeploys(ext, "", statusList, &oneYearBefore, &sevenDayBefore, 1, 2000)
	if err != nil {
		log.Error("cron process cause error:" + err.Error())
		return
	}

	if paginate.Total <= 0 {
		log.Info("get deploy record is empty")
		return
	}
	list := paginate.List
	array := list.([]DeployVO)
	ids := make([]uint, 0)
	for _, r := range array {
		id := r.Id
		ids = append(ids, id)
	}

	if len(ids) <= 0 {
		return
	}

	num := deploydao.BatchUpdateStatus(common.Cancel, "系统自动关闭", ids)
	log.Info("batch cancel approve num:" + strconv.FormatInt(num, 10))
}

func LoadById(id uint64) (*deploydao.DeployApply, error) {
	return deploydao.LoadById(id)
}

func LoadExtById(id uint64) (*deploydao.DeployApplyExt, error) {
	return deploydao.LoadDeployApplyExtById(uint(id))
}

func SaveDeployApply(apply *deploydao.DeployApply) (uint, error) {
	return deploydao.SaveDeployApply(apply)
}

func ModifyDeployInfo(apply *deploydao.DeployApply) (bool, error) {
	return deploydao.ModifyDeployInfo(apply)
}

func DockerDeployApp(da *deploydao.DeployApply) (bool, error) {
	id := da.Id
	appName := da.AppName
	ext, err := deploydao.LoadDeployApplyExtById(id)
	if err != nil {
		return false, err
	}

	app, err := appdao.GetAppByName(da.AppName)
	if err != nil {
		return false, err
	}

	appCounter := prometheus.NewCounter(
		prometheus.CounterOpts{
			Namespace: "devops",
			Name:      "app_deploy_counter",
			ConstLabels: map[string]string{
				"appName": appName,
			},
		})
	counter, loaded := appDeployCounterMap.LoadOrStore(appName, appCounter)
	prometheusCounter := counter.(prometheus.Counter)
	if !loaded {
		prometheus.MustRegister(prometheusCounter)
	}
	prometheusCounter.Inc()

	nodeApplyStatuses, err := ext.GetNodeStatus()
	if err != nil {
		return false, err
	}

	result := true
	for i, s := range nodeApplyStatuses {
		nodeId := s.NodeId
		status := s.Status
		if status == 1 {
			continue
		}
		success := deployOneNode(da, id, nodeId, app, i)
		ns := -1
		if success {
			ns = 1
		}
		nodeApplyStatuses[i].Status = ns
		ext.SetNodeStatus(nodeApplyStatuses)
		deploydao.UpdateDeployApplyExt(ext, "node_status")

		result = result && success
		if !result {
			break
		}
	}

	applyStatus := common.Approve
	if result {
		applyStatus = common.Close
	}

	// dingding通知
	config := common.GetLocalConfigInstance()
	tokens := config.Ding.Tokens
	token := tokens[rand.Intn(len(tokens))]
	msgContent := da.GetDeployMsg(result)
	msgVO := noticeservice.MsgVO{
		Title: "健康检查-发布",
		Msg:   msgContent,
		Token: token,
	}

	// 发送钉钉提醒
	noticeservice.AddMsg(msgVO)

	apply := &deploydao.DeployApply{
		Id:     id,
		Status: applyStatus,
	}

	deploydao.ModifyDeployInfo(apply)

	if result {
		// 设置当前发布版本
		appservice.UpdateAppImageVersion(da.AppName, da.GetVersion())
		ext, _ := deploydao.LoadDeployApplyExtById(id)
		ext.Logs = ext.Logs + "\n" + fmt.Sprintf("%s 版本发布[%s]成功", time.Now().Format(common.DefaultMillTimeFormat), da.GetVersion())
		deploydao.UpdateDeployApplyExt(ext, "logs")
	}

	return result, nil
}

/**
 * 发布一个节点
 * i: 序号，从0开始
 */
func deployOneNode(da *deploydao.DeployApply, id uint, nodeId uint, app *appdao.App, i int) bool {
	ch := make(chan string, 5000)
	go func() {
		for {
			exit := false
			select {
			case t, ok := <-ch:
				if ok {
					ext, _ := deploydao.LoadDeployApplyExtById(id)
					ext.Logs = ext.Logs + common.Enter + t
					deploydao.UpdateDeployApplyExt(ext, "logs")
				} else {
					exit = true
				}
			}

			if exit {
				break
			}
		}
	}()

	success := dockerservice.Deploy(nodeId, app.Id, da.GetVersion(), i+1, ch)
	return success
}

func LoadDeployApplyByCondition(appName, imageVersion string, statusList []common.DeployStatus) (*deploydao.DeployApply, error) {
	return deploydao.LoadDeployApplyByCondition(appName, imageVersion, statusList)
}

func SaveDeployApplyExt(ext *deploydao.DeployApplyExt) (bool, error) {
	return deploydao.SaveDeployApplyExt(ext)
}

func CountApplyDeployByUserId(userId uint64) (int, error) {
	return deploydao.CountApplyDeployByUserId(userId)
}
