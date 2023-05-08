package deploy

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
	"devops/src/service/deployservice"
	"devops/src/service/userservice"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

func Apply(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	deployForm := model.DeployForm{}
	err = json.Unmarshal(rawData, &deployForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	errorCallback := func(msg string) {
		c.JSON(http.StatusOK, common.DefaultFail(msg))
	}

	if valid := service.Validate(deployForm, errorCallback); !valid {
		return
	}

	userId := c.GetUint(common.ContextUserId)
	appName := deployForm.AppName
	imageVersion := deployForm.ImageVersion
	var replicas int64 = -1
	replicasInput := deployForm.Replicas
	if replicasInput != "" && common.IsNum(replicasInput) {
		repNum, _ := strconv.ParseInt(replicasInput, 0, 64)
		if repNum >= 0 {
			replicas = repNum
		}
	}

	var statusList []common.DeployStatus
	statusList = append(statusList, common.Apply, common.Approve)

	dbApply, err := deployservice.LoadDeployApplyByCondition(appName, imageVersion, statusList)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	if dbApply != nil {
		applyId := dbApply.ApplyId
		applyUser, err := userservice.GetUserInfoById(applyId)
		if err != nil {
			c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
			return
		}

		name := applyUser.GetNickName()
		c.JSON(http.StatusOK, common.DefaultFail("申请者："+name+"已经申请类似发布，请联系！"))
		return
	}

	now := time.Now()
	deployApply := model.DeployApply{
		AppName:      appName,
		ImageVersion: imageVersion,
		Replicas:     replicas,
		Description:  deployForm.Description,
		Status:       common.Apply,
		ApplyId:      userId,
		GmtModified:  &now,
		GmtCreate:    &now,
	}

	success, err := deployservice.SaveDeployApply(&deployApply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func SearchDeploys(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var deployQuery model.DeployQuery
	err = json.Unmarshal(rawData, &deployQuery)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	var statusList []common.DeployStatus
	status := deployQuery.Status
	if status == -1 {
		statusList = common.GetAllDeployStatus()
	} else {
		s, exits := common.GetDeployStatus(status)
		if !exits {
			c.JSON(http.StatusOK, common.DefaultFail("Status not match, please check!"))
			return
		}
		statusList = append(statusList, s)
	}

	userId := c.GetUint(common.ContextUserId)
	paginate, err := deployservice.SearchUserDeploys(userId, deployQuery.AppName, statusList, deployQuery.PageNum, deployQuery.PageSize)

	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}
