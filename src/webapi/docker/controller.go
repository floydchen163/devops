package docker

import (
	"devops/src/common"
	"devops/src/dao/containerdao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice"
	"devops/src/webapi/form"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

type NodeForm struct {
	Url string `json:"url"`
}

var (
	log = logger.GetInstance()
)

type DeployForm struct {
	AppId        uint   `json:"appId" validate:"required"`
	AppName      string `json:"appName" validate:"required"`
	NodeId       uint   `json:"nodeId" validate:"required"`
	ImageVersion string `json:"imageVersion" validate:"required"`
	Seq          *int   `json:"seq,omitempty"`
}

func ListNode(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var search form.SearchForm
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

	go func() {
		dockerservice.SyncContainerList(uint(id))
	}()
	containers, err := dockerservice.SearchContainers([]uint{uint(id)}, containerName, true)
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

func CreateContainer(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}
	var deployForm DeployForm
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("Json数据不符合规范"))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}
	// 输入校验，并提示
	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	hasSeq, err := appservice.HasSeq(deployForm.AppId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if hasSeq && deployForm.Seq == nil {
		c.JSON(http.StatusOK, common.DefaultFail("请输入发布序号"))
		return
	}

	// 为了及时，直接获取节点docker信息
	container, err := dockerservice.FetchNodeContainer(deployForm.NodeId, deployForm.AppName)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if *container != (containerdao.Container{}) {
		c.JSON(http.StatusOK, common.DefaultFail("当前节点存在同名容器，请检查！"))
		return
	}

	defaultSeq := 0
	if deployForm.Seq != nil {
		defaultSeq = *deployForm.Seq
	}

	go func() {
		ch := make(chan string, 5000)
		go func() {
			for {
				exit := false
				select {
				case t, ok := <-ch:
					if ok {
						fmt.Println(t)
					} else {
						exit = true
					}
				default:
					log.Info("no data")
				}

				if exit {
					break
				}
			}
		}()
		dockerservice.Deploy(deployForm.NodeId, deployForm.AppId, deployForm.ImageVersion, defaultSeq, ch)
	}()

	c.JSON(http.StatusOK, common.SuccessData(true))
}

func InspectContainer(c *gin.Context) {
	id := c.Query("id")
	if len(id) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	jsonStr, err := dockerservice.InspectContainer(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(jsonStr))
}
