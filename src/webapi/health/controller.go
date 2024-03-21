package health

import (
	"devops/src/common"
	"devops/src/dao/alarmconfigdao"
	"devops/src/service/alarmconfigservice"
	"devops/src/service/appservice"
	"devops/src/webapi/form"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"regexp"
	"strings"
)

func SearchHealth(c *gin.Context) {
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
	paginate, err := appservice.SearchAppHealthCheck(search.Name, pageNo, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paginate))
}

func EnableAlarm(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var enableForm form.AlarmEnableForm
	err = json.Unmarshal(rawData, &enableForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	success, err := alarmconfigservice.EnableAlarm(enableForm.AppName, enableForm.Enable)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func ConfigAlarm(c *gin.Context) {
	rawData, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusOK, common.ERR_REQ_BIND)
		return
	}

	var configForm form.AlarmConfigForm
	err = json.Unmarshal(rawData, &configForm)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("post data not match rule"))
		return
	}

	receivers := strings.Trim(configForm.Receivers, " ")
	AlarmToken := strings.Trim(configForm.AlarmToken, " ")
	if strings.Trim(receivers, " ") != "" {
		receiverList := strings.Split(receivers, ",")
		for _, r := range receiverList {
			p := CheckMobile(r)
			if !p {
				c.JSON(http.StatusOK, common.DefaultFail(fmt.Sprintf("%s不匹配手机号码规则", r)))
				return
			}
		}
	}
	alarmConfig := alarmconfigdao.AlarmConfig{
		AppName:    configForm.AppName,
		AlarmToken: AlarmToken,
		Receivers:  receivers,
		Restart:    configForm.Restart,
		Enable:     true,
	}

	success, err := alarmconfigservice.SaveOrUpdate(alarmConfig, "alarm_token", "receivers", "restart")
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(success))
}

func CheckMobile(phone string) bool {
	regRuler := "^1[345789]{1}\\d{9}$"
	reg := regexp.MustCompile(regRuler)
	return reg.MatchString(phone)
}
