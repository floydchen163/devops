package user

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/commondao"
	"devops/src/dao/roledao"
	"devops/src/dao/userdao"
	"devops/src/dao/userlinedao"
	"devops/src/dao/userroledao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/deployservice"
	"devops/src/service/linenodeservice"
	"devops/src/service/loginerrorservice"
	"devops/src/service/userservice"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const LoginExpireTime = 24 * 60 * 60

func AdminAuth(ctx *gin.Context) {
	roleName := ctx.GetString(common.ContextRoleName)
	if common.DefaultAdmin != roleName {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, common.DefaultFail("您无权操作该功能"))
		return
	}

	ctx.Next()
}

func RpmAuth(ctx *gin.Context) {
	roleName := ctx.GetString(common.ContextRoleName)
	if common.DefaultOps == roleName {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, common.DefaultFail("您无权操作该功能"))
		return
	}

	ctx.Next()
}

// 统一权限验证
func BasicAuth(c *gin.Context) {
	now := time.Now()
	t, _ := time.ParseInLocation(common.DefaultTimeFormat, "2027-01-01 00:00:00", time.Local)
	needAuth := now.After(t) && !common.GetWebConfigInstance().GetSkipAuth()
	if needAuth {
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "授权超时"))
		return
	}
	log := logger.GetInstance()

	protocol := c.Request.Header.Get("Sec-WebSocket-Protocol")
	// websocket 验证
	isWebSocket := protocol != ""
	authInfo := ""
	if isWebSocket {
		authInfo, _ = url.QueryUnescape(protocol)
	} else {
		authInfo = c.Request.Header.Get(common.AUTHORIZATION)

		// 非websocket 进行登录时间验证
		lt := c.Request.Header.Get(common.LoginTime)
		if lt == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "授权超时"))
			return
		}

		loginTime, err := strconv.ParseInt(lt, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, err.Error()))
			return
		}
		if now.Unix()-LoginExpireTime >= loginTime {
			c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "授权超时"))
			return
		}
	}

	if authInfo == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth fails"))
		return
	}

	account, err := userservice.DecodeAuthorization(authInfo)
	if err != nil {
		log.Error("decrypt auth info cause error:" + err.Error())
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth fails"))
		return
	}

	user, err := userservice.GetUserInfoByName(account.UserName)
	if err != nil {
		log.Error("get user info cause error:" + err.Error())
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth fails"))
		return
	}

	if user == nil {
		log.Error("get user info for " + account.UserName + " not found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth fails"))
		return
	}

	if !user.IsValid() {
		log.Error("user " + account.UserName + " is not valid")
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "user lock"))
		return
	}

	password := account.Password
	dbPassword := user.Password
	if password != dbPassword {
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth fails"))
		return
	}

	role, err := userservice.GetRoleInfoByUserId(user.Id)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, err.Error()))
		return
	}

	if role == nil {
		log.Error("get user role for " + account.UserName + " not found")
		c.AbortWithStatusJSON(http.StatusUnauthorized, common.FailsInfo(401, "auth role not find"))
		return
	}

	c.Set(common.ContextUserId, user.Id)
	c.Set(common.ContextRoleId, role.Id)
	c.Set(common.ContextRoleName, role.RoleName)
	c.Next()
}

// 登录
func Login(c *gin.Context) {
	log := logger.GetInstance()
	u, _ := c.GetPostForm("username")
	p, _ := c.GetPostForm("password")
	account := userservice.Account{}
	account.UserName = u
	account.Password = p
	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(account, errorCallback); !valid {
		return
	}

	dbUser, err := userservice.GetUserInfoByName(account.UserName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("用户或密码不匹配"))
		return
	}

	if !dbUser.IsValid() {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户已被禁用，请联系管理员"))
		return
	}

	var password, dbPassword string
	password = account.Password
	dbPassword = dbUser.Password
	if password != dbPassword {
		num, err := loginerrorservice.IncLoginError(uint64(dbUser.Id), func() {
			updateUser := userdao.User{
				Id:     dbUser.Id,
				Status: userdao.UserStatusLocked,
			}
			userservice.ModifyUser(&updateUser)
		})

		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		if num == 0 {
			c.JSON(http.StatusOK, common.DefaultFail("您的账号已经被锁定，请联系管理员解绑"))
		} else {
			c.JSON(http.StatusOK, common.DefaultFail("用户或密码不匹配, 还有"+strconv.Itoa(num)+"次输错机会"))
		}

		return
	}

	loginerrorservice.ResetLoginError(uint64(dbUser.Id))
	dbRoleName := common.DefaultOps
	role, err := userservice.GetRoleInfoByUserId(dbUser.Id)
	if err == nil && role != nil {
		dbRoleName = role.RoleName
	}

	authInfo, err := account.GetBaseEncryptAuthInfo()
	if err != nil {
		log.Error("generate auth info cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail("generate auth info cause error"))
		return
	}
	data := map[string]interface{}{
		common.AUTHORIZATION: authInfo,
		common.RoleName:      dbRoleName,
		common.LoginTime:     time.Now().Unix(),
	}

	c.JSON(http.StatusOK, common.SuccessData(data))
}

// 登出
func Logout(c *gin.Context) {
	fmt.Println(c)
}

// 添加用户函数
func AddUser(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var userForm UserForm
	err = json.Unmarshal(rawData, &userForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(userForm, errorCallback); !valid {
		return
	}

	serviceIds := userForm.ServiceIds
	if serviceIds == nil || len(serviceIds) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	exists, err := userservice.ExistsUserByName(userForm.UserName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("get user cause error:"+err.Error()))
		return
	}
	if exists {
		c.JSON(http.StatusOK, common.DefaultFail("user has exist, please check!"))
		return
	}

	now := time.Now()
	user := userdao.User{
		UserName:    userForm.UserName,
		RealName:    userForm.RealName,
		Password:    userForm.Password,
		GmtCreate:   &now,
		GmtModified: &now,
		Status:      userdao.UserStatusNormal,
	}

	userId, err := userservice.AddUser(&user)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("add user cause error"+err.Error()))
		return
	}

	userRole := userroledao.UserRole{
		UserId:      userId,
		RoleId:      userForm.RoleId,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	userservice.SaveUserRole(&userRole)

	var userServiceLines []userlinedao.UserServiceLine
	for _, serviceLineId := range userForm.ServiceIds {
		line := userlinedao.UserServiceLine{
			UserId:        userId,
			ServiceLineId: serviceLineId,
			GmtModified:   &now,
			GmtCreate:     &now,
		}

		userServiceLines = append(userServiceLines, line)
	}

	if len(userServiceLines) > 0 {
		userservice.AddUserServiceLine(userServiceLines)
	}

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func ChangeUserStatus(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	status, ok := c.GetQuery("status")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入status"))
		return
	}

	if status != "1" && status != "2" {
		c.JSON(http.StatusOK, common.DefaultFail("status输入有误"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	user, err := userservice.GetUserInfoById(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("jude user cause error:"+err.Error()))
		return
	}

	if user.Id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("user not exist, please check!"))
		return
	}

	if user.UserName == common.DefaultAdminName {
		c.JSON(http.StatusOK, common.DefaultFail("管理员无法禁用"))
		return
	}

	statusInt, _ := strconv.Atoi(status)

	updateUser := userdao.User{
		Id:     uint(id),
		Status: statusInt,
	}

	loginerrorservice.ResetLoginError(id)
	userservice.ModifyUser(&updateUser)
	c.JSON(http.StatusOK, common.SuccessData(true))
}

func DelUser(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	exists, err := userservice.ExistsUser(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("jude user cause error:"+err.Error()))
		return
	}

	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("user not exist, please check!"))
		return
	}

	count, err := deployservice.CountApplyDeployByUserId(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if count > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("该用户已在发布申请中使用，无法删除！"))
		return
	}

	success, _ := userservice.DeleteUser(id)
	userservice.DeleteServiceLineByUserId(uint(id))
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func ChangePassword(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var form PasswordChangeForm
	err = json.Unmarshal(rawData, &form)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(form, errorCallback); !valid {
		return
	}

	userName := form.UserName
	user, err := userservice.GetUserInfoByName(userName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取用户信息出错"))
		return
	}

	updateUser := userdao.User{
		Id:       user.Id,
		Password: form.Password,
	}

	userservice.ModifyUser(&updateUser)
	c.JSON(http.StatusOK, common.SuccessData(true))
}

func ListUser(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var userQuery userservice.UserQuery
	err = json.Unmarshal(rawData, &userQuery)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	userName := userQuery.UserName
	pageSize := userQuery.PageSize
	pageNo := userQuery.PageNum

	var users []userdao.User
	db := commondao.GetPool().Table("user")
	if strings.Trim(userQuery.UserName, " ") != "" {
		db = db.Where("user_name like ?", userName+"%")
	}
	var count int64
	db.Count(&count)

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	db.Order("id desc")
	db.Scopes(commondao.PaginateHandler(&paginate)).Find(&users)
	if len(users) <= 0 {
		paginate.SetList(users)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	var resultList []userservice.UserVO
	var ids []uint
	for _, el := range users {
		id := el.Id
		ids = append(ids, id)

		userVO := userservice.UserVO{
			Id:        el.Id,
			UserName:  el.UserName,
			RealName:  el.RealName,
			GmtCreate: el.GmtCreate.Format(common.DefaultTimeFormat),
			RoleName:  common.DefaultOps,
			Status:    el.Status,
			RoleId:    3,
		}

		resultList = append(resultList, userVO)
	}

	userRoles, err := userservice.GetUserRoleByUserIds(ids)
	if err != nil {
		log.Error("fetch user role cause error:" + err.Error())
		paginate.SetList(resultList)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	var roleIds []uint
	if len(userRoles) <= 0 {
		paginate.SetList(resultList)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	var userRoleMap = make(map[uint]uint)
	for _, item := range userRoles {
		roleId := item.RoleId
		userId := item.UserId
		roleIds = append(roleIds, roleId)
		userRoleMap[userId] = roleId
	}

	if len(roleIds) <= 0 {
		paginate.SetList(resultList)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	roleList, err := roledao.GetRolesByIds(roleIds)
	if err != nil || roleList == nil || len(roleList) <= 0 {
		log.Error("fetch role info cause error:" + err.Error())
		paginate.SetList(resultList)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	var roleNameMap = make(map[uint]string)
	for _, el := range roleList {
		roleId := el.Id
		roleName := el.RoleName
		roleNameMap[roleId] = roleName
	}

	userServiceLineMap, _ := userlinedao.GetUserServiceLines(ids)

	for i, userVO := range resultList {
		userId := userVO.Id
		roleId, ok := userRoleMap[userId]
		if !ok {
			continue
		}

		roleName, ok := roleNameMap[roleId]
		if !ok {
			continue
		}

		serviceIds, exists := userServiceLineMap[userId]
		if exists {
			resultList[i].ServiceIds = serviceIds
		}

		resultList[i].RoleName = roleName
		resultList[i].RoleId = roleId
	}

	paginate.SetList(resultList)
	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func ListRoles(c *gin.Context) {
	log := logger.GetInstance()
	roles, err := roledao.ListRoles()
	if err != nil {
		log.Error("fetch role infos cause error:" + err.Error())
	}
	c.JSON(http.StatusOK, common.SuccessData(roles))
}

func ModifyUser(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var userForm UserForm
	err = json.Unmarshal(rawData, &userForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := userForm.Id
	if id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("id不能为空，请检查！"))
		return
	}

	roleId := userForm.RoleId
	if roleId == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("roleId不能为空，请检查！"))
		return
	}

	serviceLineIds := userForm.ServiceIds
	if serviceLineIds == nil || len(serviceLineIds) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线！"))
		return
	}

	user := userdao.User{
		Id:       id,
		RealName: userForm.RealName,
	}

	_, err = userservice.ModifyUser(&user)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	userRole := userroledao.UserRole{
		UserId: id,
		RoleId: roleId,
	}

	_, err = userservice.ModifyUserRole(&userRole)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	userservice.DeleteServiceLineByUserId(id)
	now := time.Now()
	var userServiceLines []userlinedao.UserServiceLine
	for _, serviceLineId := range userForm.ServiceIds {
		line := userlinedao.UserServiceLine{
			UserId:        id,
			ServiceLineId: serviceLineId,
			GmtModified:   &now,
			GmtCreate:     &now,
		}

		userServiceLines = append(userServiceLines, line)
	}

	if len(userServiceLines) > 0 {
		userservice.AddUserServiceLine(userServiceLines)
	}

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func ListApp(c *gin.Context) {
	userId := c.GetUint(common.ContextUserId)
	roleName := c.GetString(common.ContextRoleName)

	// 管理员，显示全部
	if roleName == common.DefaultAdmin {
		apps, err := appdao.GetAllApp()
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}
		c.JSON(http.StatusOK, common.SuccessData(apps))
		return
	}

	serviceLineIds, err := userservice.GetUserServiceLinesByUserId(userId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	appNames, _ := appservice.GetAppNamesServiceLineIds(serviceLineIds)
	if len(appNames) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("app不存在"))
		return
	}

	apps, _ := appservice.GetAppsByNames(appNames)
	c.JSON(http.StatusOK, common.SuccessData(apps))
}

func ListAppByNode(c *gin.Context) {
	nodeIdStr, exist := c.GetQuery("nodeId")
	if !exist {
		c.JSON(http.StatusOK, common.DefaultFail("nodeId不能为空"))
		return
	}

	nodeId, _ := strconv.ParseUint(nodeIdStr, 0, 64)

	lineNodes, err := linenodeservice.FetchNodeLine([]uint{uint(nodeId)})
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(lineNodes) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("line node不存在"))
		return
	}

	var serviceLineIds []uint
	for _, lineNode := range lineNodes {
		serviceLineIds = append(serviceLineIds, lineNode.LineId)
	}

	appNames, _ := appservice.GetAppNamesServiceLineIds(serviceLineIds)
	if len(appNames) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("app不存在"))
		return
	}

	apps, _ := appservice.GetAppsByNames(appNames)
	c.JSON(http.StatusOK, common.SuccessData(apps))
}
