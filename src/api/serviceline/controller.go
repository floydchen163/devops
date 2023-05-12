package serviceline

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service/appservice"
	"devops/src/service/servicelineservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

func SearchServiceLine(c *gin.Context) {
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

	lines, err := servicelineservice.SearchServiceLines(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*lines))
}

func Add(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var line servicelineservice.ServiceLine
	err = json.Unmarshal(rawData, &line)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	lineName := line.ServiceLineName
	if lineName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入业务线名称"))
		return
	}

	if len(lineName) < 3 || len(lineName) > 30 {
		c.JSON(http.StatusOK, common.DefaultFail("业务线字符必须3-30个字符内！"))
		return
	}

	num, err := servicelineservice.CountByName(lineName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if num > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("当前业务线已经存在，请检查！"))
		return
	}

	now := time.Now()
	line.GmtCreate = &now
	line.GmtModified = &now
	success, err := servicelineservice.AddServiceLine(&line)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func Modify(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var line servicelineservice.ServiceLine
	err = json.Unmarshal(rawData, &line)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := line.Id
	if id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入业务线id"))
		return
	}

	lineName := line.ServiceLineName
	if lineName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入业务线名称"))
		return
	}

	if len(lineName) < 3 || len(lineName) > 30 {
		c.JSON(http.StatusOK, common.DefaultFail("业务线字符必须3-30个字符内！"))
		return
	}

	dbLine, err := servicelineservice.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	dbLineName := dbLine.ServiceLineName
	if lineName == dbLineName {
		c.JSON(http.StatusOK, common.DefaultFail("业务线名称没有任何变更，请检查"))
		return
	}

	num, err := servicelineservice.CountByName(lineName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if num > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("当前业务线已经存在，请检查！"))
		return
	}

	now := time.Now()
	line.GmtCreate = nil
	line.GmtModified = &now
	success, err := servicelineservice.ModifiedServiceLine(&line)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func Delete(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	if id <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	count, err := appservice.CountByLine(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if count > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("应用中还有使用业务线信息，请先删除应用中业务线属性"))
		return
	}

	success, err := servicelineservice.DelServiceLine(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}
