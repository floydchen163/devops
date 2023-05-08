package deploy

import (
	"devops/src/common"
	"devops/src/model"
	"devops/src/service"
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

	dbApply, err := service.LoadDeployApplyByCondition(appName, imageVersion, common.Apply)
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

	success, err := service.SaveDeployApply(&deployApply)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}
