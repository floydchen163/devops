package router

import (
	"devops/src/api/deploy"
	"devops/src/api/harbor"
	"devops/src/api/kubephere"
	"devops/src/api/server"
	"devops/src/api/user"
	"github.com/gin-gonic/gin"
)

func AddRouter(r *gin.Engine) {
	r.StaticFile("/", "./dist/index.html")
	r.Static("/css", "./dist/css")
	r.Static("/fonts", "./dist/fonts")
	r.Static("/js", "./dist/js")
	r.Static("/img", "./dist/img")
	r.Static("/icons", "./dist/icons")

	r.POST("/ops/user/login", user.Login)
	r.GET("/ops/server/state", server.State)
	r.POST("/ops/user/logout", user.Logout)

	authorized := r.Group("/", user.BasicAuth)
	authorized.POST("/ops/user/add", user.AddUser)
	authorized.POST("/ops/user/modify", user.ModifyUser)
	authorized.GET("/ops/user/roles", user.ListRoles)
	authorized.GET("/ops/user/delete", user.DelUser)
	authorized.POST("/ops/user/list", user.ListUser)
	authorized.POST("/ops/user/changePassword", user.ChangePassword)
	authorized.GET("/ops/harbor/appInfo", harbor.GetAppInfo)
	authorized.GET("/ops/kubephere/resources", kubephere.GetK8sResources)
	authorized.PATCH("/ops/kubephere/restart", kubephere.RestartDeploy)
	authorized.POST("/ops/kubephere/deploy", kubephere.DeployApp)
	authorized.POST("/ops/deploy/apply", deploy.Apply)
	authorized.POST("/ops/deploy/list", deploy.SearchDeploys)
	authorized.POST("/ops/deploy/approveSearch", deploy.ApproveSearch)
	authorized.GET("/ops/deploy/close", deploy.CloseDeploy)
	authorized.GET("/ops/deploy/approve", deploy.ApproveDeploy)
	authorized.GET("/ops/deploy/reject", deploy.RejectDeploy)
	authorized.GET("/ops/deploy/deploy", deploy.Deploy)
}
