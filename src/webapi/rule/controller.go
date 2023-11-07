package rule

import (
	"devops/src/common"
	"devops/src/dao/ruledao"
	"devops/src/service"
	"devops/src/service/ruleservice"
	"devops/src/webapi/form"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

func AddRule(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var forbiddenRule form.ForbiddenRuleForm
	err = json.Unmarshal(rawData, &forbiddenRule)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(forbiddenRule, errorCallback); !valid {
		return
	}

	ruleName := forbiddenRule.RuleName
	fromDate, err := time.ParseInLocation(common.DefaultTimeFormat, forbiddenRule.FromDate+" 00:00:00", time.Local)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("开始时间格式不匹配，请检查！"))
		return
	}
	toDate, err := time.ParseInLocation(common.DefaultTimeFormat, forbiddenRule.EndDate+" 23:59:59", time.Local)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("结束时间格式不匹配，请检查！"))
		return
	}

	now := time.Now()
	rule := ruledao.DeployForbiddenRule{
		RuleName:    ruleName,
		FromDate:    &fromDate,
		EndDate:     &toDate,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	id, err := ruleservice.Add(&rule)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(id))
}

func Search(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search form.SearchForm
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

	rules, err := ruleservice.Search(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*rules))
}

func DelRule(c *gin.Context) {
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

	success, err := ruleservice.Delete(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}
