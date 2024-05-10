package main

import (
	"devops/src/common"
	"devops/src/logger"
	"devops/src/router"
	"devops/src/service/appservice"
	"devops/src/service/deployservice"
	"devops/src/service/dockerservice"
	"devops/src/service/noticeservice"
	"devops/src/service/tagservice"
	"fmt"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

const HttpLogPath = "./log/http.log"

func main() {
	// sync image infos
	tagservice.SyncImageInfos()
	// sync app info
	dockerservice.SyncInfo()

	// schedule remove unused images
	dockerservice.RemoveUnusedImages()

	appservice.DoHealthCheck()

	// dingtalk
	noticeservice.DoMsg()
	// 处理未处理的申请
	deployservice.CronProcessApproveStatus()

	log := logger.GetInstance()
	config := common.GetLocalConfigInstance()
	var output io.Writer

	if _, err := os.Stat(HttpLogPath); err != nil {
		if os.IsNotExist(err) {
			f, _ := filepath.Abs(HttpLogPath)
			p := filepath.Join(f, "../")
			os.Mkdir(p, 0755)
		}
	}
	f, err := os.OpenFile(HttpLogPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		output = os.Stdout
	} else {
		output = f
	}
	r := gin.Default()
	logConfig := gin.LoggerConfig{
		Output: output,
	}

	r.Use(gin.LoggerWithConfig(logConfig))
	// 进行压缩
	excludedPaths := []string{common.PrometheusMetricsPath}
	r.Use(gzip.Gzip(gzip.DefaultCompression, gzip.WithExcludedPaths(excludedPaths)))
	router.AddRouter(r)
	address := fmt.Sprintf(":%s", config.Service.Port)
	server := &http.Server{
		Addr:    address,
		Handler: r,
	}

	quit := make(chan os.Signal)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)

	go func() {
		<-quit
		log.Info("receive interrupt signal")
		dockerservice.GetConnManager().CloseAll()
		if err := server.Close(); err != nil {
			log.Error("Server Close:" + err.Error())
		}
	}()

	if err := server.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Error("Server closed under request")
		} else {
			log.Error("Server closed unexpect")
		}
	}

	log.Error("Server exiting")
}
