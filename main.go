package main

import (
	"devops/src/logger"
	"devops/src/model"
	"devops/src/router"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"os/signal"
)

func main() {
	log := logger.GetInstance()
	config := model.GetLocalConfigInstance()
	f, err := os.OpenFile("./log/http.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {

	}
	r := gin.Default()
	logConfig := gin.LoggerConfig{
		Output: f,
	}

	r.Use(gin.LoggerWithConfig(logConfig))
	router.AddRouter(r)
	address := fmt.Sprintf(":%s", config.Service.Port)
	server := &http.Server{
		Addr:    address,
		Handler: r,
	}

	quit := make(chan os.Signal)
	signal.Notify(quit, os.Interrupt)

	go func() {
		<-quit
		log.Info("receive interrupt signal")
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
