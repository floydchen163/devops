package config

import (
	"devops/src/common"
	"devops/src/dao/configdao"
	"devops/src/service/configservice"
	"devops/src/webapi/form"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func AddConfig(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var form ConfigForm
	err = json.Unmarshal(rawData, &form)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	name := form.ConfigName
	if strings.Trim(name, " ") == "" {
		c.JSON(http.StatusOK, common.DefaultFail("配置名称不能为空"))
		return
	}

	if len(name) > 60 {
		c.JSON(http.StatusOK, common.DefaultFail("配置名称不能超过60个字符"))
		return
	}

	match, err := regexp.MatchString("^[.a-zA-Z0-9_-]*$", name)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	if !match {
		c.JSON(http.StatusOK, common.DefaultFail("配置名称只能包含字母、数字、下划线、横杠"))
		return
	}

	desc := form.ConfigDesc
	if strings.Trim(desc, " ") == "" {
		c.JSON(http.StatusOK, common.DefaultFail("配置描述不能为空"))
		return
	}
	if strings.Trim(form.Content, " ") == "" {
		c.JSON(http.StatusOK, common.DefaultFail("配置内容不能为空"))
		return
	}
	config, err := configservice.GetConfig(name)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if config != nil {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("当前配置名称[%s]已存在", name)))
		return
	}

	now := time.Now()
	config = &configdao.Config{
		ConfigName:  form.ConfigName,
		ConfigDesc:  form.ConfigDesc,
		Content:     form.Content,
		IsParseVals: form.IsParseVals,
		GmtCreate:   &now,
		GmtModified: &now,
	}

	configId, err := configservice.AddConfig(config)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(configId))
}

func DeleteConfig(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	success, err := configservice.DeleteConfig(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func FetchRelationApps(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	apps, err := configservice.FetchRelationApps(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	configAppVos := []ConfigAppVO{}
	if len(apps) == 0 {
		c.JSON(http.StatusOK, common.SuccessData(configAppVos))
		return
	}

	for _, app := range apps {
		configAppVos = append(configAppVos, ConfigAppVO{
			AppName:     app.AppName,
			GmtCreate:   app.GmtCreate.Format(common.DefaultTimeFormat),
			GmtModified: app.GmtModified.Format(common.DefaultTimeFormat),
		})
	}
	c.JSON(http.StatusOK, common.SuccessData(configAppVos))
}

func UpdateConfig(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var form ConfigForm
	err = json.Unmarshal(rawData, &form)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	id := form.Id
	if id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}
	config, err := configservice.GetConfigById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if config == nil {
		c.JSON(http.StatusOK, common.DefaultFail("id not exist"))
		return
	}

	now := time.Now()
	config = &configdao.Config{
		Id:          id,
		ConfigName:  form.ConfigName,
		ConfigDesc:  form.ConfigDesc,
		Content:     form.Content,
		IsParseVals: form.IsParseVals,
		GmtModified: &now,
	}

	success, err := configservice.UpdateConfig(config, "content", "is_parse_vals", "gmt_modified")

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func SearchConfig(c *gin.Context) {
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
	paginate, err := configservice.Search(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func GetConfig(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	config, err := configservice.GetConfigById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(config))
}
