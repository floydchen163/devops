package serviceline

import (
	"devops/src/common"
	"devops/src/dao/appdao"
	"devops/src/dao/linedao"
	"devops/src/dao/linenode"
	"devops/src/dao/userlinedao"
	"devops/src/service/appservice"
	"devops/src/service/deploytimeconfigservice"
	"devops/src/service/servicelineservice"
	"devops/src/service/userservice"
	"devops/src/webapi/form"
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

	lines, err := servicelineservice.SearchServiceLines(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*lines))
}

func LineApps(c *gin.Context) {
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

	apps, err := appservice.GetAppInfosServiceLineIds([]uint64{id})
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(apps) <= 0 {
		c.JSON(http.StatusOK, common.SuccessData([]appdao.App{}))
		return
	}

	var lineApps []LineAppVO
	for _, item := range apps {
		lineVO := LineAppVO{
			GmtCreate:   item.GmtCreate.Format(common.DefaultTimeFormat),
			GmtModified: item.GmtModified.Format(common.DefaultTimeFormat),
			AppName:     item.AppName,
		}
		lineApps = append(lineApps, lineVO)
	}

	c.JSON(http.StatusOK, common.SuccessData(lineApps))
}

func GetLineUser(c *gin.Context) {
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

	users, err := userservice.GetUserInfosByServiceLineId(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	var resultList = make([]LineUserVO, 0)
	if len(users) <= 0 {
		c.JSON(http.StatusOK, common.SuccessData(resultList))
		return
	}

	for _, item := range users {
		userVO := LineUserVO{
			UserName:  item.UserName,
			RealName:  item.RealName,
			Status:    item.Status,
			GmtCreate: item.GmtCreate.Format(common.DefaultTimeFormat),
		}
		resultList = append(resultList, userVO)
	}

	c.JSON(http.StatusOK, common.SuccessData(resultList))
}

func GetLineNode(c *gin.Context) {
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
	nodes, err := servicelineservice.GetNodesByLineId(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	var resultList = make([]LineNodeVO, 0)
	if len(nodes) <= 0 {
		c.JSON(http.StatusOK, common.SuccessData(resultList))
		return
	}

	for _, item := range nodes {
		status := ""
		if item.IsOnline() {
			status = "Online"
		} else {
			status = "Offline"
		}
		nodeVO := LineNodeVO{
			NodeName: item.NodeName,
			Ip:       item.Ip,
			Status:   status,
		}
		resultList = append(resultList, nodeVO)
	}

	c.JSON(http.StatusOK, common.SuccessData(resultList))
}

func Add(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var line linedao.ServiceLine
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

	num, err := linedao.CountByName(lineName)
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
	success, err := linedao.AddServiceLine(&line)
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

	var line linedao.ServiceLine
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

	dbLine, err := linedao.LoadById(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	dbLineName := dbLine.ServiceLineName
	if lineName == dbLineName {
		c.JSON(http.StatusOK, common.DefaultFail("业务线名称没有任何变更，请检查"))
		return
	}

	num, err := linedao.CountByName(lineName)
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
	success, err := linedao.ModifiedServiceLine(&line)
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

	count, err := appdao.CountByLine(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if count > 0 {
		c.JSON(http.StatusOK, common.DefaultFail("应用中还有使用业务线信息，请先删除应用中业务线属性"))
		return
	}

	exists, err := userlinedao.ExistUsers(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if exists {
		c.JSON(http.StatusOK, common.DefaultFail("业务线下还有用户，请先删除业务线下用户"))
		return
	}

	exists, err = linenode.ExistNodes(id)

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	if exists {
		c.JSON(http.StatusOK, common.DefaultFail("业务线下还有节点，请先删除业务线下节点"))
		return
	}

	success, err := linedao.DelServiceLine(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("获取数据出错"+err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func AddLineDeployTimeConfig(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var lineDeployTimeConfigVO deploytimeconfigservice.LineDeployTimeConfigVO
	err = json.Unmarshal(rawData, &lineDeployTimeConfigVO)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	if lineDeployTimeConfigVO.FromTime == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入发布开始时间"))
		return
	}

	if lineDeployTimeConfigVO.ToTime == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入发布结束时间"))
		return
	}

	if lineDeployTimeConfigVO.FromTime >= lineDeployTimeConfigVO.ToTime {
		c.JSON(http.StatusOK, common.DefaultFail("发布开始时间不能大于等于发布结束时间"))
		return
	}

	if lineDeployTimeConfigVO.WeekDay < 0 || lineDeployTimeConfigVO.WeekDay > 6 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入正确的星期几"))
		return
	}

	success, err := deploytimeconfigservice.AddLineDeployTimeConfig(&lineDeployTimeConfigVO)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func DeleteLineDeployTimeConfig(c *gin.Context) {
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

	success, err := deploytimeconfigservice.DeleteLineDeployTimeConfig(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func FetchTimeConfigByLineId(c *gin.Context) {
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

	timeConfigs, err := deploytimeconfigservice.FetchTimeConfigByLineId(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(timeConfigs))
}
