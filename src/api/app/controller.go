package app

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service/appservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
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

	var app appservice.App
	err = json.Unmarshal(rawData, &app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := app.Id
	if id <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入应用ID"))
		return
	}

	serviceLineId := app.ServiceLineId
	if serviceLineId <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	now := time.Now()
	app.GmtCreate = nil
	app.GmtModified = &now

	success, err := appservice.ModifyApp(&app)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}
