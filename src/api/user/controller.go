package user

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
	"time"
)

// 统一权限验证
func BasicAuth(c *gin.Context) {
	log := logger.GetInstance()
	authInfo := c.Request.Header.Get(common.AUTHORIZATION)
	if authInfo == "" {
		c.AbortWithStatusJSON(http.StatusOK, common.FailsInfo(401, "auth fails"))
		return
	}

	account, err := model.DecodeAuthorization(authInfo)
	if err != nil {
		log.Error("decrypt auth info cause error:" + err.Error())
		c.AbortWithStatusJSON(http.StatusOK, common.FailsInfo(401, "auth fails"))
		return
	}

	user := model.User{}
	err = service.GetPool().Table("user").Where("user_name=?", account.UserName).First(&user).Error
	if err != nil {
		log.Error("get user info cause error:" + err.Error())
		c.AbortWithStatusJSON(http.StatusOK, common.FailsInfo(401, "auth fails"))
		return
	}

	password := account.Password
	dbPassword := user.Password
	if password != dbPassword {
		c.AbortWithStatusJSON(http.StatusOK, common.FailsInfo(401, "auth fails"))
		return
	}

	c.Set(common.ContextUserId, user.Id)
}

// 登录
func Login(c *gin.Context) {
	log := logger.GetInstance()
	u, _ := c.GetPostForm("username")
	p, _ := c.GetPostForm("password")
	account := model.Account{}
	account.UserName = u
	account.Password = p
	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(account, errorCallback); !valid {
		return
	}

	var dbUser model.User

	err := service.GetPool().Table("user").Where("user_name=?", account.UserName).First(&dbUser).Error
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("user or password not match"))
		return
	}
	var password, dbPassword string
	password = account.Password
	dbPassword = dbUser.Password
	if password != dbPassword {
		c.JSON(http.StatusOK, common.DefaultFail("user or password not match"))
		return
	}

	dbUserRole := model.UserRole{}
	dbRoleName := common.DEFAULT_OPS
	err = service.GetPool().Table("user_role").Where("user_id=?", dbUser.Id).Find(&dbUserRole).Error
	if err == nil && dbUserRole != (model.UserRole{}) {
		roleId := dbUserRole.RoleId
		dbRole := model.Role{}
		err = service.GetPool().Table("role").Where("id=?", roleId).Find(&dbRole).Error
		if err == nil && dbRole != (model.Role{}) {
			dbRoleName = dbRole.RoleName
		}
	}

	authInfo, err := account.GetBaseEncryptAuthInfo()
	if err != nil {
		log.Error("generate auth info cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail("generate auth info cause error"))
		return
	}
	data := map[string]interface{}{
		common.AUTHORIZATION: authInfo,
		common.ROLE_NAME:     dbRoleName,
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

	var userForm model.UserForm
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
	var count int64
	service.GetPool().Table("user").Where("user_name=?", userForm.UserName).Count(&count)
	if count >= 1 {
		c.JSON(http.StatusOK, common.DefaultFail("user has exist, please check!"))
		return
	}

	now := time.Now()
	user := model.User{
		UserName:    userForm.UserName,
		RealName:    userForm.RealName,
		Password:    userForm.Password,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	service.GetPool().Table("user").Create(&user)

	userId := user.Id
	userRole := model.UserRole{
		UserId:      userId,
		RoleId:      userForm.RoleId,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	service.GetPool().Table("user_role").Create(&userRole)
	c.JSON(http.StatusOK, common.SuccessData(true))
}

func DelUser(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	id := val
	var count int64
	db := service.GetPool()
	db.Table("user").Where("id=?", id).Count(&count)
	if count <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("user not exist, please check!"))
		return
	}

	db.Exec("delete from user_role where user_id = ?", id)
	db.Exec("delete from user where id=?", id)

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func ChangePassword(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var form model.PasswordChangeForm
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

	var user model.User
	id := form.Id
	if err = service.GetPool().Table("user").Where("id=?", id).Find(&user).Error; err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("当前用户不存在"))
		return
	}

	dbPassword := user.Password
	if dbPassword != form.OldPassword {
		c.JSON(http.StatusOK, common.DefaultFail("老密码不匹配"))
		return
	}

	service.GetPool().Table("user").Where("id=?", id).Update("password", form.Password)
	c.JSON(http.StatusOK, common.SuccessData(true))
}

func ListUser(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var userQuery model.UserQuery
	err = json.Unmarshal(rawData, &userQuery)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	userName := userQuery.UserName
	pageSize := userQuery.PageSize
	pageNo := userQuery.PageNum

	var users []model.User
	db := service.GetPool().Table("user")
	if strings.Trim(userQuery.UserName, "") != "" {
		db = db.Where("user_name like ?", userName+"%")
	}
	var count int64
	db.Count(&count)

	paginate := common.Paginate{
		PageNum:  pageNo,
		Total:    int(count),
		PageSize: pageSize,
	}

	db.Scopes(service.PaginateHandler(&paginate)).Find(&users)
	if len(users) <= 0 {
		paginate.SetList(users)
		c.JSON(http.StatusOK, common.SuccessData(paginate))
		return
	}

	var resultList []model.UserVO
	var ids []uint
	for _, el := range users {
		id := el.Id
		ids = append(ids, id)

		userVO := model.UserVO{
			Id:        el.Id,
			UserName:  el.UserName,
			RealName:  el.RealName,
			GmtCreate: el.GmtCreate.Format("2006-01-02 15:04:05"),
			RoleName:  common.DEFAULT_OPS,
			RoleId:    3,
		}

		resultList = append(resultList, userVO)
	}

	var userRoles []model.UserRole
	err = service.GetPool().Table("user_role").Where("user_id in ?", ids).Find(&userRoles).Error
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

	var roleList []model.Role
	err = service.GetPool().Table("role").Where("id in ?", roleIds).Find(&roleList).Error
	if err != nil {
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

		resultList[i].RoleName = roleName
		resultList[i].RoleId = roleId
	}

	paginate.SetList(resultList)
	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func ListRoles(c *gin.Context) {
	log := logger.GetInstance()
	var roles []model.Role
	err := service.GetPool().Table("role").Find(&roles).Error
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

	var userForm model.UserForm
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

	db := service.GetPool()
	user := model.User{
		Id:       id,
		RealName: userForm.RealName,
	}

	err = db.Table("user").Where("id=?", id).UpdateColumns(user).Error
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	userRole := model.UserRole{
		UserId: id,
		RoleId: roleId,
	}

	err = db.Table("user_role").Where("user_id = ?", id).Updates(&userRole).Error
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(true))
}
