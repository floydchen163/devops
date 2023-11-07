package harbor

import (
	"devops/src/common"
	"devops/src/service/tagservice"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetAppInfo(c *gin.Context) {
	appName := c.Query("appName")
	if appName == "" {
		c.JSON(http.StatusOK, common.DefaultFail("请输入appName"))
		return
	}

	appInfoPoint := tagservice.FetchAppInfo(appName)
	if appInfoPoint == nil {
		c.JSON(http.StatusOK, common.DefaultFail("app not exists"))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(*appInfoPoint))
}

func GetImagePaths(c *gin.Context) {
	paths, err := tagservice.FetchAllImages()
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData(paths))
}
