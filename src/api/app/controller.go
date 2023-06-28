package app

import (
	"database/sql"
	"devops/src/common"
	"devops/src/logger"
	"devops/src/model"
	"devops/src/service/appservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

func SearchApp(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search model.SearchForm
	err = json.Unmarshal(rawData, &search)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	pageNo := search.PageNum
	if pageNo <= 0 {
		pageNo = 1
	}

	pageSize := search.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	paginate, err := appservice.SearchApps(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func Modify(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var appVO model.AppVO
	err = json.Unmarshal(rawData, &appVO)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := appVO.Id
	if id <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用ID"))
		return
	}

	serviceLineId := appVO.ServiceLineId
	if serviceLineId <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	now := time.Now()
	serviceName := appVO.ServiceName
	var nullServiceName sql.NullString
	if serviceName != "" {
		nullServiceName.Valid = true
		nullServiceName.String = serviceName
	}

	app := appservice.App{
		Id:            appVO.Id,
		GmtModified:   &now,
		ServiceName:   nullServiceName,
		ServiceLineId: appVO.ServiceLineId,
		GmtCreate:     nil,
	}

	success, err := appservice.ModifyApp(&app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func Delete(c *gin.Context) {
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

	success, err := appservice.DelApp(id)
	if err != nil {
		log.Error("delete app cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail("删除应用出错！"))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}
