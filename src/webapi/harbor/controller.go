package harbor

import (
	"devops/src/common"
	"devops/src/service/tagservice"
	"github.com/gin-gonic/gin"
	"net/http"
	"sort"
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

	tags := appInfoPoint.Tags
	if tags != nil && len(tags) > 0 {
		sort.SliceStable(tags, func(i, j int) bool {
			ti := tags[i].PushTime
			tj := tags[j].PushTime

			// nil 值排在最后（降序时）
			if ti == nil && tj == nil {
				return false
			}
			if ti == nil {
				return false // i 是 nil，排在后面
			}
			if tj == nil {
				return true // j 是 nil，i 排在前面
			}

			// 降序：时间越大的越靠前
			return ti.Sub(*tj) > 0
		})
	}

	appInfoPoint.Tags = tags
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
