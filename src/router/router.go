package router

import (
	"devops/src/api/app"
	"devops/src/api/deploy"
	"devops/src/api/harbor"
	"devops/src/api/kubephere"
	"devops/src/api/rule"
	"devops/src/api/server"
	"devops/src/api/serviceline"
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

	baseAuthorized := r.Group("", user.BasicAuth)
	rpmAuthorized := baseAuthorized.Group("", user.RpmAuth)
	adminAuthorized := baseAuthorized.Group("", user.AdminAuth)

	rpmAuthorized.GET("/ops/deploy/approve", deploy.ApproveDeploy)
	rpmAuthorized.GET("/ops/deploy/reject", deploy.RejectDeploy)
	rpmAuthorized.GET("/ops/shell/:appName/:podName/:containerName", kubephere.Exec)
	rpmAuthorized.PATCH("/ops/kubephere/restart", kubephere.RestartDeploy)
	rpmAuthorized.POST("/ops/kubephere/scale", kubephere.ScaleApp)
	rpmAuthorized.POST("/ops/kubephere/rollback", kubephere.Rollback)
	rpmAuthorized.GET("/ops/kubephere/getRollbackTags", kubephere.GetAppTags)
	rpmAuthorized.DELETE("/ops/kubephere/pod/delete/:appName/:podName", kubephere.DeletePod)

	adminAuthorized.POST("/ops/user/add", user.AddUser)
	adminAuthorized.POST("/ops/user/modify", user.ModifyUser)
	adminAuthorized.GET("/ops/user/delete", user.DelUser)
	adminAuthorized.POST("/ops/app/search", app.SearchApp)
	adminAuthorized.POST("/ops/app/modify", app.Modify)
	adminAuthorized.GET("/ops/app/delete", app.Delete)
	adminAuthorized.POST("/ops/line/search", serviceline.SearchServiceLine)
	adminAuthorized.POST("/ops/line/add", serviceline.Add)
	adminAuthorized.POST("/ops/line/modify", serviceline.Modify)
	adminAuthorized.GET("/ops/line/delete", serviceline.Delete)
	adminAuthorized.POST("/ops/rule/search", rule.Search)
	adminAuthorized.POST("/ops/rule/addRule", rule.AddRule)
	adminAuthorized.GET("/ops/rule/delete", rule.DelRule)

	baseAuthorized.GET("/ops/user/roles", user.ListRoles)
	baseAuthorized.POST("/ops/user/list", user.ListUser)
	baseAuthorized.GET("/ops/app/userList", user.ListApp)
	baseAuthorized.POST("/ops/user/changePassword", user.ChangePassword)
	baseAuthorized.GET("/ops/harbor/appInfo", harbor.GetAppInfo)
	baseAuthorized.GET("/ops/kubephere/resources", kubephere.GetK8sResources)
	baseAuthorized.GET("/ops/kubephere/pods", kubephere.GetK8sPods)
	baseAuthorized.POST("/ops/deploy/apply", deploy.Apply)
	baseAuthorized.POST("/ops/deploy/list", deploy.SearchDeploys)
	baseAuthorized.POST("/ops/deploy/approveSearch", deploy.ApproveSearch)
	baseAuthorized.GET("/ops/deploy/close", deploy.CloseDeploy)
	baseAuthorized.GET("/ops/deploy/deploy", deploy.Deploy)
	baseAuthorized.GET("/ops/kubephere/log", deploy.GetLogs)
}
