package main

import (
	"devops/src/logger"
	"devops/src/service/appservice"
	"devops/src/service/deployservice"
	"devops/src/service/dockerservice"
	"devops/src/service/noticeservice"
	"devops/src/service/tagservice"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// sync image infos
	tagservice.SyncImageInfos()
	// sync app info
	dockerservice.SyncInfo()

	// schedule remove unused images
	dockerservice.RemoveUnusedImages()

	appservice.DoHealthCheck()
	// 处理未处理的申请
	deployservice.CronProcessApproveStatus()

	noticeservice.DoMsg()

	log := logger.GetInstance()
	quit := make(chan os.Signal)
	signal.Notify(quit, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
	<-quit
	log.Info("receive interrupt signal")
}
