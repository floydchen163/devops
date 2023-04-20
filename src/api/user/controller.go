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

	account, err := model.GetDecryptAuthInfo(authInfo)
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
}

// 登录
func Login(c *gin.Context) {
	log := logger.GetInstance()
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var account model.Account
	var dbUser model.User
	err = json.Unmarshal(rawData, &account)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(account, errorCallback); !valid {
		return
	}

	err = service.GetPool().Table("user").Where("user_name=?", account.UserName).First(&dbUser).Error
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

	authInfo, err := account.GetEncryptAuthInfo()
	if err != nil {
		log.Error("generate auth info cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail("generate auth info cause error"))
		return
	}
	data := map[string]interface{}{
		common.AUTHORIZATION: authInfo,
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

	var user model.User
	err = json.Unmarshal(rawData, &user)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(user, errorCallback); !valid {
		return
	}
	var count int64
	service.GetPool().Table("user").Where("user_name=?", user.UserName).Count(&count)
	if count >= 1 {
		c.JSON(http.StatusOK, common.DefaultFail("user has exist, please check!"))
		return
	}

	now := time.Now()
	user.GmtCreate = &now
	user.GmtModified = &now
	service.GetPool().Table("user").Create(&user)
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
	if userQuery.UserName != "" {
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
	paginate.SetList(users)
	c.JSON(http.StatusOK, common.SuccessData(paginate))
}
