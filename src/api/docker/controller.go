package docker

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service/dockerservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

type NodeForm struct {
	Url string `json:"url"`
}

func ListNode(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search model.SearchForm
	err = json.Unmarshal(rawData, &search)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match node search"))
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

	nodes, err := dockerservice.Search(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*nodes))
}

func AddNode(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var nodeForm NodeForm
	err = json.Unmarshal(rawData, &nodeForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match node url"))
		return
	}

	url := nodeForm.Url
	url = strings.Trim(url, " ")
	if url == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入api地址"))
		return
	}

	id, err := dockerservice.Add(url)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(id))
}

func DeleteNode(c *gin.Context) {
	val, ok := c.GetQuery("id")
	if !ok {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(val) {
		id, _ = strconv.ParseUint(val, 0, 64)
	}

	exists, err := dockerservice.ExistsNode(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("check node cause error:"+err.Error()))
		return
	}

	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("node not exist, please check!"))
		return
	}
	success, err := dockerservice.DeleteNode(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	c.JSON(http.StatusOK, common.SuccessData(success))
}

func ListContainer(c *gin.Context) {
	idStr := strings.Trim(c.Query("id"), " ")
	containerName := c.Query("name")
	if idStr == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	var id uint64 = 0
	if common.IsNum(idStr) {
		id, _ = strconv.ParseUint(idStr, 0, 64)
	}

	exists, err := dockerservice.ExistsNode(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("check node cause error:"+err.Error()))
		return
	}

	if !exists {
		c.JSON(http.StatusOK, common.DefaultFail("node not exist, please check!"))
		return
	}

	dockerservice.SyncContainerList(uint(id))
	containers, err := dockerservice.FetchContainers(uint(id), containerName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(containers))
}

func StartContainer(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	success, err := dockerservice.StartContainer(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func StopContainer(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	success, err := dockerservice.StopContainer(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func GetContainerLog(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	logs, err := dockerservice.GetContainerLog(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if strings.Trim(logs, " ") == "" {
		logs = "no log info"
	}

	c.JSON(http.StatusOK, common.SuccessData(logs))
}

func RemoveContainer(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	success, err := dockerservice.RemoveContainer(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func RestartContainer(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	success, err := dockerservice.RestartContainer(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))

}
