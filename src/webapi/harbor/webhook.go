package harbor

import (
	"devops/src/common"
	"devops/src/dao/tagdao"
	"devops/src/logger"
	"devops/src/service/tagservice"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"net/http"
	"strings"
)

func HandleWebhook(c *gin.Context) {
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("read body error: "+err.Error()))
		return
	}

	var payload tagdao.HarborWebhookPayload
	err = json.Unmarshal(body, &payload)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail("parse body error: "+err.Error()))
		return
	}

	logger.GetInstance().Info(fmt.Sprintf("receiver harbor webhook for content:%s", string(body)))
	if strings.ToLower(payload.Type) != "push_artifact" {
		c.JSON(http.StatusOK, common.DefaultFail("unsupported event type: "+payload.Type))
		return
	}

	if len(payload.EventData.Resources) == 0 {
		c.JSON(http.StatusOK, common.DefaultFail("no resources in event data"))
		return
	}

	err = tagservice.HandleArtifactPushed(&payload)
	if err != nil {
		c.JSON(http.StatusOK, common.DefaultFail(err.Error()))
		return
	}

	c.JSON(http.StatusOK, common.SuccessData("ok"))
}
