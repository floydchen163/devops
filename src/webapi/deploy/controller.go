package deploy

import (
	"database/sql"
	"devops/src/common"
	"devops/src/dao/applydeploynodedao"
	"devops/src/dao/deploydao"
	"devops/src/dao/nodedao"
	"devops/src/dao/tagdao"
	"devops/src/dao/userroledao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/deployservice"
	"devops/src/service/dockerservice"
	"devops/src/service/noticeservice"
	"devops/src/service/ruleservice"
	"devops/src/service/tagservice"
	"devops/src/service/userservice"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var log = logger.GetInstance()

// 申请发布单
func Apply(c *gin.Context) {
	config := common.GetLocalConfigInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := DeployForm{}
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
	app, err := appservice.GetAppByName(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	imageVersion := deployForm.GetImageVersion()

	var statusList []common.DeployStatus
	statusList = append(statusList, common.Approve)

	dbApply, err := deployservice.LoadDeployApplyByCondition(appName, imageVersion, statusList)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	containers, err := dockerservice.FetchContainersByName(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(containers) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("请联系管理员添加应用[%s]容器", appName)))
		return
	}

	replicas := len(containers)

	existImageVersion := ""
	if app.ImgVersion.Valid {
		existImageVersion = app.GetFullImage()
	} else {
		container := containers[0]
		existImageVersion = fmt.Sprintf("%s:%s", container.ContainerImage, container.ImageVersion)
	}

	//if imageVersion == existImageVersion {
	//	c.JSON(http.StatusOK, common.DefaultFail("当前版本正在使用，请修改版本！"))
	//	return
	//}

	if dbApply != nil {
		// 校验如果发布相同应用版本的审核记录，如果有提示
		applyId := dbApply.ApplyId
		applyUser, err := userservice.GetUserInfoById(applyId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		name := applyUser.GetNickName()
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("申请者：%s已经申请类似发布，请联系！", name)))
		return
	}

	now := time.Now()
	deployApply := deploydao.DeployApply{
		AppName:          appName,
		FromImageVersion: existImageVersion,
		FromReplicas:     int64(replicas),
		ImageVersion:     imageVersion,
		Replicas:         int64(replicas),
		Description:      deployForm.Description,
		Status:           common.Apply,
		ApplyId:          userId,
		GmtModified:      &now,
		GmtCreate:        &now,
		Resources:        app.Resources,
	}

	id, err := deployservice.SaveDeployApply(&deployApply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	var nodeIds []uint
	for _, item := range containers {
		nodeIds = append(nodeIds, item.NodeId)
	}

	nodeMap := make(map[uint]nodedao.Node, 0)
	if len(nodeIds) > 0 {
		n, err := nodedao.FetchNodeMapByIds(nodeIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		nodeMap = n
	}

	var applyDeployNodes []applydeploynodedao.ApplyDeployNode
	for _, item := range containers {
		applyDeployNode := applydeploynodedao.ApplyDeployNode{
			ApplyId:     uint64(id),
			NodeId:      uint64(item.NodeId),
			Status:      1,
			GmtCreate:   &now,
			GmtModified: &now,
		}

		if node, ok := nodeMap[uint(item.NodeId)]; ok {
			applyDeployNode.NodeIp = node.Ip
		}

		applyDeployNodes = append(applyDeployNodes, applyDeployNode)
	}

	if len(applyDeployNodes) > 0 {
		_, err = applydeploynodedao.BatchAdd(applyDeployNodes)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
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

	c.JSON(http.StatusOK, common.SuccessData(id))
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

	var deployQuery deployservice.DeployQuery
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

	var deployQuery deployservice.DeployQuery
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

	applyInfo, err := deployservice.LoadById(id)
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
			c.JSON(http.StatusOK, common.DefaultFail("节假日禁止发布，如需紧急发布，请联系管理员审批！"))
			return
		}

		deployDurings := common.GetLocalConfigInstance().DeployDuringList
		var allowDeployDuring bool
		if len(deployDurings) <= 0 {
			allowDeployDuring = true
		} else {
			for _, deployDuring := range deployDurings {
				if deployDuring.StartTime == "" || deployDuring.EndTime == "" {
					allowDeployDuring = true
					break
				}

				now := time.Now()
				startTime, err := time.ParseInLocation(common.DefaultTimeFormat, now.Format(common.DefaultDateTimeFormat)+" "+deployDuring.StartTime, time.Local)
				if err != nil {
					c.JSON(http.StatusOK, common.DefaultFail("配置开始时间格式错误"))
					return
				}
				endTime, err := time.ParseInLocation(common.DefaultTimeFormat, now.Format(common.DefaultDateTimeFormat)+" "+deployDuring.EndTime, time.Local)
				if err != nil {
					c.JSON(http.StatusOK, common.DefaultFail("配置结束时间格式错误"))
				}

				if startTime.After(endTime) {
					c.JSON(http.StatusOK, common.DefaultFail("配置的开始时间不能大于结束时间"))
					break
				}

				if now.After(startTime) && now.Before(endTime) {
					allowDeployDuring = true
					break
				}
			}
		}

		if !allowDeployDuring {
			c.JSON(http.StatusOK, common.DefaultFail("当前时段禁止发布，如需紧急发布，请联系管理员审批！"))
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

	applyInfo, err := deployservice.LoadById(id)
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

	success, err := deployservice.ModifyDeployInfo(&deploy)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

// 回滚
func Rollback(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := DeployForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
		return
	}

	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	appName := deployForm.AppName
	imageVersion := deployForm.GetImageVersion()
	app, _ := appservice.GetAppByName(appName)
	if app == nil {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("App:%s不存在，请检查", appName)))
		return
	}
	roleName := c.GetString(common.ContextRoleName)
	userId := c.GetUint(common.ContextUserId)
	permission := false
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		serviceLineIds, err := userservice.GetUserServiceLinesByUserId(userId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appNames, err := appservice.GetAppNamesServiceLineIds(serviceLineIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		appMap := make(map[string]string, len(appNames))
		if len(appNames) > 0 {
			for i, e := range appNames {
				appMap[e] = appNames[i]
			}
		}

		_, permission = appMap[appName]
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户没有回滚["+appName+"]的权限"))
		return
	}

	appPath := app.GetShortImage()
	currentVersion := app.ImgVersion.String
	appInfo := tagservice.FetchAppInfo(appPath)
	tagsMap := make(map[string]tagdao.AppTag)
	if appInfo != nil && len(appInfo.Tags) > 0 {
		tags := appInfo.Tags
		for i, e := range tags {
			name := e.Name
			_, exists := tagsMap[name]
			if exists {
				continue
			}
			tagsMap[name] = tags[i]
		}
	}

	splitSign := -1
	if splitSign = strings.LastIndex(imageVersion, ":"); splitSign == -1 {
		c.JSON(http.StatusOK, common.DefaultFail("版本信息格式不符合要求，请检查！"))
		return
	}

	chooseVersion := imageVersion[splitSign+1:]
	chooseTag, exists := tagsMap[chooseVersion]
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("当前版本[%s]不存在，请检查！", imageVersion)))
		return
	}
	currentTag, exists := tagsMap[currentVersion]

	o := chooseTag.PushTime
	p := currentTag.PushTime
	// 选择的版本比当前晚
	if o != nil && p != nil && o.Sub(*p) > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("无法现在更新版本回滚！"))
		return
	}

	containers, err := dockerservice.FetchContainersByName(appName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(containers) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("请联系管理员添加应用[%s]容器", appName)))
		return
	}

	replicas := len(containers)

	now := time.Now()
	deployApply := deploydao.DeployApply{
		AppName:          appName,
		FromImageVersion: app.GetFullImage(),
		FromReplicas:     int64(replicas),
		ImageVersion:     imageVersion,
		Replicas:         int64(replicas),
		Description:      deployForm.Description,
		Status:           common.Close,
		ApplyId:          userId,
		OperatorId:       userId,
		GmtModified:      &now,
		GmtCreate:        &now,
		Resources:        app.Resources,
	}

	id, err := deployservice.SaveDeployApply(&deployApply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	var nodeIds []uint
	for _, item := range containers {
		nodeIds = append(nodeIds, item.NodeId)
	}

	nodeMap := make(map[uint]nodedao.Node, 0)
	if len(nodeIds) > 0 {
		n, err := nodedao.FetchNodeMapByIds(nodeIds)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		nodeMap = n
	}

	var applyDeployNodes []applydeploynodedao.ApplyDeployNode
	for _, item := range containers {
		applyDeployNode := applydeploynodedao.ApplyDeployNode{
			ApplyId:     uint64(id),
			NodeId:      uint64(item.NodeId),
			Status:      1,
			GmtCreate:   &now,
			GmtModified: &now,
		}

		if node, exists := nodeMap[item.NodeId]; exists {
			applyDeployNode.NodeIp = node.Ip
		}
		applyDeployNodes = append(applyDeployNodes, applyDeployNode)
	}

	if len(applyDeployNodes) > 0 {
		_, err = applydeploynodedao.BatchAdd(applyDeployNodes)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
	}

	deployApply.Id = id
	go func() {
		deployservice.DockerDeployApp(&deployApply)
	}()

	c.JSON(http.StatusOK, common.SuccessData(true))
}

// 发布发布单
func Deploy(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	applyInfo, err := deployservice.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if !applyInfo.IsApprove() {
		c.JSON(http.StatusOK, common.DefaultFail("当前发布单不是同意状态，无法发布，请检查!"))
		return
	}

	app, err := appservice.GetAppByName(applyInfo.AppName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	version := applyInfo.GetFromVersion()
	if app.ImgVersion.Valid {
		version = app.ImgVersion.String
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

	// 新发布版本比现有版本新，允许发布，否则提示
	currentVersion := version
	toVersion := applyInfo.GetVersion()
	currentTag, exists := tagMap[currentVersion]
	if !exists {
		//	c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
		//	return
		log.Info(fmt.Sprintf("current tag %s not exist", currentTag.Name))
	}

	_, exists = tagMap[toVersion]
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("申请期间，应用版本已更新，请关闭该发布单，重新申请！"))
		return
	}

	// 发布
	go func() {
		deployservice.DockerDeployApp(applyInfo)
	}()

	now := time.Now()
	newDeployInfo := deploydao.DeployApply{
		Id:          applyInfo.Id,
		Status:      common.Close,
		PublishTime: &now,
		GmtModified: &now,
	}

	success, err := deployservice.ModifyDeployInfo(&newDeployInfo)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

type Pair struct {
	Key   string
	Value int
}

func GetDeployLog(c *gin.Context) {
	val, exists := c.GetQuery("id")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	ext, err := deployservice.LoadExtById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	content := ""
	if *ext != (deploydao.DeployApplyExt{}) {
		content = ext.Logs
	}

	c.JSON(http.StatusOK, common.SuccessData(content))
}

func GetApplyNodeList(c *gin.Context) {
	val, exists := c.GetQuery("id")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	applyNodeList, err := deployservice.FetchDeployNodeInfoVO(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(applyNodeList))
}

func GetApplyNodeLog(c *gin.Context) {
	val, exists := c.GetQuery("id")
	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	log, err := deployservice.FetchDeployNodeLog(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(log))
}
