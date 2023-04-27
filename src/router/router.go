package router

import (
	"devops/src/api/harbor"
	"devops/src/api/kubephere"
	"devops/src/api/user"
	"github.com/gin-gonic/gin"
)

func AddRouter(r *gin.Engine) {
	r.POST("/user/login", user.Login)
	r.POST("/user/logout", user.Logout)

	authorized := r.Group("/", user.BasicAuth)
	authorized.POST("/user/add", user.AddUser)
	authorized.POST("/user/list", user.ListUser)
	authorized.POST("/user/changePassword", user.ChangePassword)
	authorized.GET("/harbor/appInfo", harbor.GetAppInfo)
	authorized.GET("/kubephere/resources", kubephere.GetK8sResources)
	authorized.PATCH("/kubephere/restart", kubephere.RestartDeploy)
	authorized.POST("/kubephere/deploy", kubephere.DeployApp)
}
