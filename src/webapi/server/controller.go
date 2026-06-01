package server

import (
	"devops/src/common"
	"github.com/gin-gonic/gin"
	"net/http"
)

type StateInfo struct {
	Version        string `json:"version"`
	StandaloneMode string `json:"standaloneMode"`
	FunctionMode   string `json:"functionMode"`
}

func State(c *gin.Context) {
	stateInfo := StateInfo{
		Version:        "1.1.7.2",
		StandaloneMode: "standalone",
		FunctionMode:   "function",
	}

	c.JSON(http.StatusOK, common.SuccessData(stateInfo))
}
