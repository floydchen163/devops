package docker

import (
	"context"
	"devops/src/common"
	"devops/src/dao/containerdao"
	"devops/src/dao/linenode"
	"devops/src/dao/nodedao"
	"devops/src/dao/nodelogdao"
	"devops/src/dao/userlinedao"
	"devops/src/logger"
	"devops/src/service"
	"devops/src/service/appservice"
	"devops/src/service/dockerservice"
	"devops/src/service/dockerservice/dockerproxy"
	"devops/src/service/linenodeservice"
	"devops/src/service/nodelogservice"
	"devops/src/service/opssync"
	"devops/src/webapi/form"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type NodeForm struct {
	Id             uint   `json:"id,omitempty"`
	Url            string `json:"url"`
	ServiceLineIds []uint `json:"serviceLineIds"`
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

	nodes, err := dockerservice.Search(search.Name, search.ServiceLineId, pageNo, pageSize)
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

	serviceLineIds := nodeForm.ServiceLineIds
	if len(serviceLineIds) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	id, err := dockerservice.Add(url)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	var lineNodes []linenode.LineNode
	for _, serviceLineId := range serviceLineIds {
		now := time.Now()
		lineNode := linenode.LineNode{
			LineId:      serviceLineId,
			NodeId:      id,
			GmtCreate:   &now,
			GmtModified: &now,
		}
		lineNodes = append(lineNodes, lineNode)
	}

	linenodeservice.BatchCreate(lineNodes)
	c.JSON(http.StatusOK, common.SuccessData(id))
}

func ModifyNode(c *gin.Context) {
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
	id := nodeForm.Id
	if id == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请输入id"))
		return
	}

	serviceLineIds := nodeForm.ServiceLineIds
	if len(serviceLineIds) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("请选择业务线"))
		return
	}

	nodeLineList, err := linenodeservice.FetchNodeLine([]uint{id})
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if len(nodeLineList) <= 0 {
		c.JSON(http.StatusOK, common.DefaultFail("当前节点未关联业务线，请先关联业务线"))
		return
	}

	var lineNodeIdMap = make(map[uint]uint)
	for _, nodeLine := range nodeLineList {
		lineNodeIdMap[nodeLine.LineId] = nodeLine.Id
	}

	var LineNodes []linenode.LineNode
	for _, serviceLineId := range serviceLineIds {
		if _, ok := lineNodeIdMap[serviceLineId]; ok {
			delete(lineNodeIdMap, serviceLineId)
		} else {
			now := time.Now()
			lineNode := linenode.LineNode{
				LineId:      serviceLineId,
				NodeId:      id,
				GmtCreate:   &now,
				GmtModified: &now,
			}
			LineNodes = append(LineNodes, lineNode)
		}
	}

	if len(lineNodeIdMap) > 0 {
		var ids []uint
		for _, id := range lineNodeIdMap {
			ids = append(ids, id)
		}
		linenodeservice.DeleteByIds(ids)
	}

	if len(LineNodes) > 0 {
		linenodeservice.BatchCreate(LineNodes)
	}

	c.JSON(http.StatusOK, common.SuccessData(true))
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

	opssync.RemoveSync(uint(id))
	success, err := dockerservice.DeleteNode(id)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	linenodeservice.Delete(id)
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

	node, err := dockerservice.FetchNodeById(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("fetch node info cause error:"+err.Error()))
		return
	}
	go func() {
		nodeSync := opssync.GetSync(*node)
		nodeSync.SyncContainers(false)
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

	waitStr := c.DefaultQuery("wait", "true")

	success, err := dockerservice.RestartContainer(id, true)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("%s参数错误：[%v]", waitStr, err)))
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
						nodeLog, err := nodelogservice.GetNodeLog(deployForm.NodeId)
						if err != nil {
							log.Error(fmt.Sprintf("fetch log cause error:%v", err))
							exit = true
						}

						// 数据库不存在节点日志
						var id uint = 0
						now := time.Now()
						if (*nodeLog == nodelogdao.NodeLog{}) {
							nodeLog = &nodelogdao.NodeLog{
								NodeId:      deployForm.NodeId,
								GmtModified: &now,
								GmtCreate:   &now,
								Log:         "",
							}
							id, err = nodelogservice.CreateNodeLog(*nodeLog)
							if err != nil {
								log.Error(fmt.Sprintf("create log cause error:%v", err))
								exit = true
							}
						} else {
							id = nodeLog.Id
						}

						log := nodeLog.Log

						updateObj := &nodelogdao.NodeLog{
							Id:          id,
							GmtModified: &now,
						}

						if now.Sub(*nodeLog.GmtCreate) >= 2*time.Hour {
							updateObj.GmtCreate = &now
							updateObj.Log = t
						} else {
							log = log + common.Enter + t
							updateObj.Log = log
						}

						nodelogservice.UpdateNodeLog(*updateObj)
					} else {
						exit = true
					}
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

	data := make(map[string]interface{})
	data["content"] = jsonStr
	c.JSON(http.StatusOK, common.SuccessData(data))
}

func Exec(c *gin.Context) {
	containerId := c.Param("containerId")
	if len(containerId) != 64 {
		c.JSON(http.StatusOK, common.DefaultFail("id不符合格式，请检查"))
		return
	}

	container, err := dockerservice.FetchContainer(containerId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}
	if container == nil {
		c.JSON(http.StatusOK, common.DefaultFail("当前容器不存在，请检查"))
		return
	}

	if *container == (containerdao.Container{}) {
		c.JSON(http.StatusOK, common.DefaultFail("容器不存在，请检查"))
		return
	}

	nodeId := container.NodeId
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("容器不存在，请检查"))
		return
	}

	permission := false
	roleName := c.GetString(common.ContextRoleName)
	if roleName == common.DefaultAdmin {
		permission = true
	} else if roleName == common.DefaultOps {
		permission = false
	} else {
		app, err := appservice.GetAppByName(container.ContainerName)
		if err != nil {
			log.Error("get app by name cause error:" + err.Error())
			permission = false
		}

		if app == nil {
			permission = false
		} else {
			serviceLineId := app.ServiceLineId
			userId := c.GetUint(common.ContextUserId)
			permission, err = userlinedao.Exist(userId, serviceLineId)
			if err != nil {
				c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
				return
			}
		}
	}

	if !permission {
		c.JSON(http.StatusOK, common.DefaultFail("你无权限打开容器，请检查"))
		return
	}

	var upGrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		Subprotocols: []string{c.Request.Header.Get("Sec-WebSocket-Protocol")},
	}

	conn, err := upGrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error("upgrade cause error:" + err.Error())
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	defer conn.Close()

	// websocket做了特殊处理
	url := node.GetDockerUrl()
	operator := dockerproxy.CreateOperator(url)
	execId, resp, hc, err := operator.Exec(containerId)
	defer closeClient(hc)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	connManager := dockerservice.GetConnManager()
	connManager.AddConn(execId, resp)
	defer connManager.Close(execId)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)

	// 当任一 goroutine 退出时，调用 cancel 通知另一个也退出
	go func() {
		defer wg.Done()
		defer cancel()
		readMsg(ctx, conn, execId)
	}()

	go func() {
		defer wg.Done()
		defer cancel()
		writeMsg(ctx, conn, resp.Conn)
	}()

	wg.Wait()
}

func closeClient(client *client.Client) {
	if client != nil {
		client.Close()
	}
}

func readMsg(ctx context.Context, conn *websocket.Conn, execId string) {
	resp, ok := dockerservice.GetConnManager().GetConn(execId)
	if !ok {
		return
	}
	block := make([]byte, 4096)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			resp, ok = dockerservice.GetConnManager().GetConn(execId)
			if !ok {
				return
			}
			num, err := resp.Reader.Read(block)
			if err != nil {
				log.Error("read mesage target cause error:" + err.Error())
				return
			}
			text := block[0:num]
			// 解决 Could not decode a text frame as UTF-8问题，把非UTF-8清理掉
			utf8Str := strings.ToValidUTF8(string(text), "")
			err = conn.WriteMessage(websocket.TextMessage, []byte(utf8Str))
			if err != nil {
				log.Info(fmt.Sprintf("write cause error:%v", err.Error()))
				return
			}
		}
	}
}

func writeMsg(ctx context.Context, conn *websocket.Conn, targetConn net.Conn) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			messageType, p, err := conn.ReadMessage()
			if err != nil {
				log.Error(fmt.Sprintf("web read cause error:%v", err.Error()))
				return
			}

			if messageType != websocket.TextMessage {
				continue
			}

			// 解决 Could not decode a text frame as UTF-8问题，进行了base64加密
			cmd, err := base64.StdEncoding.DecodeString(string(p))
			if err != nil {
				log.Error("write0 message target cause error:" + err.Error())
				return
			}
			_, err = targetConn.Write(cmd)
			if err != nil {
				log.Error("write1 message target cause error:" + err.Error())
				return
			}
		}
	}
}

func GetNodeLog(c *gin.Context) {
	idStr := strings.Trim(c.Query("nodeId"), " ")
	if idStr == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入节点ID"))
		return
	}

	var id uint64 = 0
	if common.IsNum(idStr) {
		id, _ = strconv.ParseUint(idStr, 0, 64)
	}

	log, err := nodelogservice.GetLogs(uint(id))
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(log))
}
