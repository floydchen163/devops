package deploy

import (
	"database/sql"
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/deploydao"
	"devops/src/dao/tagdao"
	"devops/src/dao/userroledao"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/deployservice"
	"devops/src/service/healthservice"
	"devops/src/service/kubesphere"
	"devops/src/service/noticeservice"
	"devops/src/service/ruleservice"
	"devops/src/service/tagservice"
	"devops/src/service/userservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 申请发布单
func Apply(c *gin.Context) {
	config := common.GetLocalConfigInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := model.DeployForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	// 输入校验，并提示
	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	userId := c.GetUint(common.ContextUserId)
	appName := deployForm.AppName
	app, err := appdao.GetAppByName(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	imageVersion := deployForm.ImageVersion
	var replicas int64 = -1
	replicasInput := deployForm.Replicas
	if replicasInput != "" && common.IsNum(replicasInput) {
		repNum, _ := strconv.ParseInt(replicasInput, 0, 64)
		if repNum >= 0 {
			replicas = repNum
		}
	}

	var statusList []common.DeployStatus
	statusList = append(statusList, common.Approve)

	dbApply, err := deploydao.LoadDeployApplyByCondition(appName, imageVersion, statusList)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	resource, err := kubesphere.GetResourceInfo(app.Resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	deployInfo := resource.GetDeployInfo()
	if imageVersion == deployInfo.ImageVersion {
		c.JSON(http.StatusOK, common.DefaultFail("当前版本正在使用，请修改版本！"))
		return
	}

	if dbApply != nil {
		// 校验如果发布相同应用版本的审核记录，如果有提示
		applyId := dbApply.ApplyId
		applyUser, err := userservice.GetUserInfoById(applyId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		name := applyUser.GetNickName()
		c.JSON(http.StatusOK, common.DefaultFail("申请者："+name+"已经申请类似发布，请联系！"))
		return
	}

	now := time.Now()
	deployApply := deploydao.DeployApply{
		AppName:          appName,
		FromImageVersion: deployInfo.ImageVersion,
		FromReplicas:     deployInfo.Replicas,
		ImageVersion:     imageVersion,
		Replicas:         replicas,
		Description:      deployForm.Description,
		Status:           common.Apply,
		ApplyId:          userId,
		GmtModified:      &now,
		GmtCreate:        &now,
		Resources:        app.Resources,
	}

	success, err := deploydao.SaveDeployApply(&deployApply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	uu, err := userservice.GetUserInfoById(userId)
	if err == nil {
		tokens := config.Ding.Tokens
		token := tokens[rand.Intn(len(tokens))]
		nn := uu.GetNickName()
		msgContent := deployApply.GetApplyMsg(nn)
		msgVO := noticeservice.MsgVO{
			Title: "健康检查-发布",
			Msg:   msgContent,
			Token: token,
		}

		// 发送钉钉提醒
		noticeservice.AddMsg(msgVO)
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

// 关闭发布单
func CloseDeploy(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	// 更新发布状态为取消
	success, err := deployservice.CloseDeploy(id)

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

// 我的发布单查询
func SearchDeploys(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var deployQuery model.DeployQuery
	err = json.Unmarshal(rawData, &deployQuery)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	var statusList []common.DeployStatus
	status := deployQuery.Status
	if status == -1 {
		statusList = common.GetAllDeployStatus()
	} else {
		s, exits := common.GetDeployStatus(status)
		if !exits {
			c.JSON(http.StatusOK, common.DefaultFail("Status not match, please check!"))
			return
		}
		statusList = append(statusList, s)
	}

	userId := c.GetUint(common.ContextUserId)
	roleId := c.GetUint(common.ContextRoleId)
	userExt := userroledao.UserRoleExt{
		UserId:   userId,
		RoleName: common.DefaultOps,
		RoleId:   roleId,
	}
	paginate, err := deployservice.SearchUserDeploys(userExt, deployQuery.AppName, statusList, nil, nil, deployQuery.PageNum, deployQuery.PageSize)

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

// 审批列表查询
func ApproveSearch(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var deployQuery model.DeployQuery
	err = json.Unmarshal(rawData, &deployQuery)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	var statusList []common.DeployStatus
	status := deployQuery.Status
	if status == -1 {
		statusList = common.GetAllDeployStatus()
	} else {
		s, exits := common.GetDeployStatus(status)
		if !exits {
			c.JSON(http.StatusOK, common.DefaultFail("Status not match, please check!"))
			return
		}
		statusList = append(statusList, s)
	}

	roleName := c.GetString(common.ContextRoleName)
	if roleName == common.DefaultOps {
		c.JSON(http.StatusOK, common.DefaultFail("ops无法使用该功能"))
		return
	}

	userId := c.GetUint(common.ContextUserId)
	roleId := c.GetUint(common.ContextRoleId)
	userExt := userroledao.UserRoleExt{
		UserId:   userId,
		RoleId:   roleId,
		RoleName: roleName,
	}

	fromDateStr := deployQuery.FromDate
	endDateStr := deployQuery.EndDate

	var fromDate *time.Time = nil
	var endDate *time.Time = nil
	if fromDateStr != "" {
		from, err := time.ParseInLocation(common.DefaultTimeFormat, fromDateStr+" 00:00:00", time.Local)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		fromDate = &from
	}

	if endDateStr != "" {
		end, err := time.ParseInLocation(common.DefaultTimeFormat, endDateStr+" 23:59:59", time.Local)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		endDate = &end
	}

	paginate, err := deployservice.SearchUserDeploys(userExt, deployQuery.AppName, statusList, fromDate, endDate, deployQuery.PageNum, deployQuery.PageSize)

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

// 同意
func ApproveDeploy(c *gin.Context) {
	config := common.GetLocalConfigInstance()
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	applyInfo, err := deploydao.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if !applyInfo.IsApply() {
		c.JSON(http.StatusOK, common.DefaultFail("当前发布单不是申请状态，无法审批，请检查!"))
		return
	}

	roleName := c.GetString(common.ContextRoleName)
	// 紧急发布，仅admin能审批
	if common.DefaultAdmin != roleName {
		forbidden, err := ruleservice.IsForbidden()
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		if forbidden {
			c.JSON(http.StatusOK, common.DefaultFail("当前时间禁止发布，如需紧急发布，请联系管理员审批！"))
			return
		}
	}

	now := time.Now()
	deploy := deploydao.DeployApply{
		Id:          uint(id),
		Status:      common.Approve,
		OperatorId:  c.GetUint(common.ContextUserId),
		GmtModified: &now,
	}

	success, err := deploydao.ModifyDeployInfo(&deploy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	uu, err := userservice.GetUserInfoById(c.GetUint(common.ContextUserId))
	if err == nil {
		applyInfo.GmtModified = &now
		tokens := config.Ding.Tokens
		token := tokens[rand.Intn(len(tokens))]
		msgContent := applyInfo.GetApprovalMsg(uu.GetNickName())
		msgVO := noticeservice.MsgVO{
			Title: "健康检查-发布",
			Msg:   msgContent,
			Token: token,
		}

		// 发布钉钉提醒
		noticeservice.AddMsg(msgVO)
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

// 拒绝
func RejectDeploy(c *gin.Context) {
	val, exists := c.GetQuery("id")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	reason, exists := c.GetQuery("rejectReason")
	if !exists || reason == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入拒绝理由"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	applyInfo, err := deploydao.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if !applyInfo.IsApply() {
		c.JSON(http.StatusOK, common.DefaultFail("当前发布单不是申请状态，无法审批，请检查!"))
		return
	}

	userId := c.GetUint(common.ContextUserId)

	now := time.Now()
	var rejectReason = sql.NullString{
		Valid:  true,
		String: reason,
	}

	deploy := deploydao.DeployApply{
		Id:           uint(id),
		Status:       common.Reject,
		RejectReason: rejectReason,
		OperatorId:   userId,
		GmtModified:  &now,
	}

	success, err := deploydao.ModifyDeployInfo(&deploy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

// 发布发布单
func Deploy(c *gin.Context) {
	log := logger.GetInstance()
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	applyInfo, err := deploydao.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if !applyInfo.IsApprove() {
		c.JSON(http.StatusOK, common.DefaultFail("当前发布单不是同意状态，无法发布，请检查!"))
		return
	}

	appName := applyInfo.AppName
	fromImageVersion := applyInfo.FromImageVersion
	imageVersion := applyInfo.ImageVersion

	resource, err := kubesphere.GetResourceInfo(applyInfo.Resources, appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	deployInfo := resource.GetDeployInfo()
	if fromImageVersion != deployInfo.ImageVersion {
		currentImageVersion := deployInfo.ImageVersion
		if currentImageVersion == imageVersion {
			c.JSON(http.StatusOK, common.DefaultFail("当前版本已发布，请手动关闭发布单！"))
			return
		}

		imageName := applyInfo.GetImageName()
		appTags, err := tagservice.GetAppTags(imageName)
		if err != nil || len(appTags) <= 0 {
			c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
			return
		}

		tagMap := make(map[string]tagdao.ImageTag)
		for _, item := range appTags {
			tagMap[item.Name] = item
		}

		// 新发布版本比现有版本新，允许发布，否则提现
		currentVersion := getVersion(currentImageVersion)
		toVersion := getVersion(imageVersion)
		currentTag, exists := tagMap[currentVersion]
		if !exists {
			c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
			return
		}

		tag, exists := tagMap[toVersion]
		if !exists {
			c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
			return
		}

		if tag.Id < currentTag.Id {
			c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
			return
		}
	}

	replicas := applyInfo.Replicas
	callback := func(num int) {
		app, err := appdao.GetAppByName(appName)
		if err != nil {
			log.Error("fetch data cause error:" + err.Error())
			return
		}
		serviceName := app.GetServiceName()
		if serviceName != "" {
			healthservice.DelayAlarm(serviceName, num)
		} else {
			log.Info("serviceName is empty for:" + appName)
		}
	}

	resource, err = deployservice.DeployApp(applyInfo.Resources, appName, imageVersion, replicas, callback)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	now := time.Now()
	newDeployInfo := deploydao.DeployApply{
		Id:          applyInfo.Id,
		Status:      common.Close,
		PublishTime: &now,
		GmtModified: &now,
	}

	success, err := deploydao.ModifyDeployInfo(&newDeployInfo)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func getVersion(imageVersion string) string {
	images := strings.Split(imageVersion, ":")
	if len(images) <= 1 {
		return ""
	}
	return images[1]
}

func GetLogs(c *gin.Context) {
	podName, exists := c.GetQuery("podName")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入Pod名称"))
		return
	}
	containerName, exists := c.GetQuery("containerName")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入容器名称"))
		return
	}
	tailLine, exists := c.GetQuery("tailLine")
	if !exists {
		tailLine = "1000"
	}

	follow, exists := c.GetQuery("follow")
	if !exists {
		follow = "false"
	}

	bytes, err := kubesphere.GetPodsLogs(podName, containerName, tailLine, follow)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(string(bytes)))
}
