package harbor

import (
	"devops/src/common"
	"devops/src/harbor"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetAppInfo(c *gin.Context) {
	appName := c.Query("appName")
	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入appName"))
		return
	}

	appInfoPoint := harbor.FetchAppInfo(appName)
	if appInfoPoint == nil {
		c.JSON(http.StatusOK, common.DefaultFail("app not exists"))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*appInfoPoint))
}

