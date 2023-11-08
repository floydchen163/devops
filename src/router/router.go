package router

import (
	"devops/src/common"
	"devops/src/webapi/app"
	"devops/src/webapi/deploy"
	"devops/src/webapi/docker"
	"devops/src/webapi/harbor"
	"devops/src/webapi/kubephere"
	"devops/src/webapi/metrics"
	"devops/src/webapi/rule"
	"devops/src/webapi/server"
	"devops/src/webapi/serviceline"
	"devops/src/webapi/user"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func AddRouter(r *gin.Engine) {
	r.StaticFile("/", "./dist/index.html")
	r.Static("/css", "./dist/css")
	r.Static("/fonts", "./dist/fonts")
	r.Static("/js", "./dist/js")
	r.Static("/img", "./dist/img")
	r.Static("/icons", "./dist/icons")

	r.POST(common.LoginPath, user.Login)
	r.GET(common.StateInfoPath, server.State)
	r.POST(common.LogoutPath, user.Logout)
	r.GET(common.PrometheusMetricsPath, metrics.PromHandler(promhttp.Handler()))

	baseAuthorized := r.Group("", user.BasicAuth)
	rpmAuthorized := baseAuthorized.Group("", user.RpmAuth)
	adminAuthorized := baseAuthorized.Group("", user.AdminAuth)

	rpmAuthorized.GET(common.DeployApprovePath, deploy.ApproveDeploy)
	rpmAuthorized.GET(common.DeployRejectPath, deploy.RejectDeploy)
	rpmAuthorized.GET(common.ContainerShellPath, kubephere.Exec)
	rpmAuthorized.PATCH(common.ContainerRestartPath, kubephere.RestartDeploy)
	rpmAuthorized.POST(common.ContainerScalePath, kubephere.ScaleApp)
	rpmAuthorized.POST(common.ContainerRollbackPath, kubephere.Rollback)
	rpmAuthorized.GET(common.RollbackTagPath, kubephere.GetAppTags)
	rpmAuthorized.DELETE(common.ContainerDeletePath, kubephere.DeletePod)
	rpmAuthorized.GET(common.DeployYmlInfoPath, kubephere.GetYmlInfo)
	rpmAuthorized.POST(common.YmlDeployPath, kubephere.YmlDeploy)
	rpmAuthorized.GET(common.AppRestartPath, app.AppRestart)
	rpmAuthorized.POST(common.AppRollbackPath, app.AppRollback)

	adminAuthorized.POST(common.UserAddPath, user.AddUser)
	adminAuthorized.POST(common.UserUpdatePath, user.ModifyUser)
	adminAuthorized.GET(common.UserDeletePath, user.DelUser)
	adminAuthorized.POST(common.AppSearchPath, app.SearchApp)
	adminAuthorized.POST(common.AppUpdatePath, app.Modify)
	adminAuthorized.GET(common.AppDeletePath, app.Delete)
	adminAuthorized.POST(common.AppAddPath, app.Add)
	adminAuthorized.GET(common.AppTemplateGetPath, app.AppTemplateGet)
	adminAuthorized.POST(common.AppTemplateEditPath, app.EditAppTemplate)
	adminAuthorized.GET(common.AppHasSeqPath, app.AppHasSeq)

	adminAuthorized.POST(common.LineSearchPath, serviceline.SearchServiceLine)
	adminAuthorized.POST(common.LineAddPath, serviceline.Add)
	adminAuthorized.POST(common.LineUpdatePath, serviceline.Modify)
	adminAuthorized.GET(common.LineDeletePath, serviceline.Delete)
	adminAuthorized.POST(common.RuleSearchPath, rule.Search)
	adminAuthorized.POST(common.RuleAddPath, rule.AddRule)
	adminAuthorized.GET(common.RuleDeletePath, rule.DelRule)

	adminAuthorized.POST(common.NodeListPath, docker.ListNode)
	adminAuthorized.POST(common.AddNodePath, docker.AddNode)
	adminAuthorized.GET(common.DeleteNodePath, docker.DeleteNode)
	adminAuthorized.GET(common.ContainerListPath, docker.ListContainer)
	adminAuthorized.GET(common.ContainerStartPath, docker.StartContainer)
	adminAuthorized.GET(common.ContainerStopPath, docker.StopContainer)
	baseAuthorized.GET(common.ContainerDockerLogPath, docker.GetContainerLog)
	adminAuthorized.GET(common.ContainerRemovePath, docker.RemoveContainer)
	rpmAuthorized.GET(common.ContainerDockerRestartPath, docker.RestartContainer)
	adminAuthorized.POST(common.ContainerCreatePath, docker.CreateContainer)
	baseAuthorized.GET(common.ContainerInspectPath, docker.InspectContainer)

	baseAuthorized.GET(common.UserRolePath, user.ListRoles)
	baseAuthorized.POST(common.UserListPath, user.ListUser)
	baseAuthorized.GET(common.AppListPath, user.ListApp)
	baseAuthorized.POST(common.UserChangePasswordPath, user.ChangePassword)
	baseAuthorized.GET(common.HarborAppInfoPath, harbor.GetAppInfo)
	baseAuthorized.GET(common.HarborImagePaths, harbor.GetImagePaths)
	baseAuthorized.GET(common.AppContainerPath, app.FetchAppContainers)

	baseAuthorized.GET(common.DeployResourcesPath, kubephere.GetK8sResources)
	baseAuthorized.GET(common.DeployPodsPath, kubephere.GetK8sPods)
	baseAuthorized.POST(common.UserDeployApplyPath, deploy.Apply)
	baseAuthorized.POST(common.UserDeployListPath, deploy.SearchDeploys)
	baseAuthorized.POST(common.UserDeploySearchPath, deploy.ApproveSearch)
	baseAuthorized.GET(common.UserDeployClosePath, deploy.CloseDeploy)
	baseAuthorized.GET(common.UserDeployPath, deploy.Deploy)
	baseAuthorized.GET(common.ContainerLogPath, deploy.GetLogs)
	baseAuthorized.GET(common.DeployLogPath, deploy.GetDeployLog)
	baseAuthorized.POST(common.UserSearchPath, app.UserSearchApp)

}
