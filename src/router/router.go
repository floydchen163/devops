package router

import (
	"devops/src/common"
	"devops/src/webapi/app"
	"devops/src/webapi/config"
	"devops/src/webapi/deploy"
	"devops/src/webapi/docker"
	"devops/src/webapi/harbor"
	"devops/src/webapi/health"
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
	rpmAuthorized.GET(common.RollbackTagPath, app.GetAppTags)
	rpmAuthorized.GET(common.AppRestartPath, app.AppRestart)
	rpmAuthorized.POST(common.AppRollbackPath, deploy.Rollback)

	adminAuthorized.POST(common.UserAddPath, user.AddUser)
	adminAuthorized.POST(common.UserUpdatePath, user.ModifyUser)
	adminAuthorized.GET(common.UserDeletePath, user.DelUser)
	adminAuthorized.GET(common.UserChangeStatusPath, user.ChangeUserStatus)
	adminAuthorized.POST(common.AppSearchPath, app.SearchApp)
	adminAuthorized.POST(common.AppUpdatePath, app.Modify)
	adminAuthorized.GET(common.AppDeletePath, app.Delete)
	adminAuthorized.POST(common.AppAddPath, app.Add)
	adminAuthorized.GET(common.AppTemplateGetPath, app.AppTemplateGet)
	adminAuthorized.POST(common.AppTemplateEditPath, app.EditAppTemplate)
	adminAuthorized.GET(common.AppHasSeqPath, app.AppHasSeq)

	adminAuthorized.POST(common.LineSearchPath, serviceline.SearchServiceLine)
	adminAuthorized.GET(common.LineAppPath, serviceline.LineApps)
	adminAuthorized.GET(common.LineUserPath, serviceline.GetLineUser)
	adminAuthorized.GET(common.LineNodePath, serviceline.GetLineNode)
	adminAuthorized.POST(common.LineAddPath, serviceline.Add)
	adminAuthorized.POST(common.LineUpdatePath, serviceline.Modify)
	adminAuthorized.GET(common.LineDeletePath, serviceline.Delete)
	adminAuthorized.POST(common.LineDeployTimeConfigAddPath, serviceline.AddLineDeployTimeConfig)
	adminAuthorized.GET(common.LineDeployTimeConfigDeletePath, serviceline.DeleteLineDeployTimeConfig)
	adminAuthorized.GET(common.LineDeployTimeConfigFetchPath, serviceline.FetchTimeConfigByLineId)
	adminAuthorized.POST(common.RuleSearchPath, rule.Search)
	adminAuthorized.POST(common.RuleAddPath, rule.AddRule)
	adminAuthorized.GET(common.RuleDeletePath, rule.DelRule)

	adminAuthorized.POST(common.NodeListPath, docker.ListNode)
	adminAuthorized.POST(common.AddNodePath, docker.AddNode)
	adminAuthorized.POST(common.ModifyNodePath, docker.ModifyNode)
	adminAuthorized.GET(common.DeleteNodePath, docker.DeleteNode)
	adminAuthorized.GET(common.ContainerListPath, docker.ListContainer)
	adminAuthorized.GET(common.ContainerStartPath, docker.StartContainer)
	adminAuthorized.GET(common.ContainerStopPath, docker.StopContainer)
	baseAuthorized.GET(common.ContainerDockerLogPath, docker.GetContainerLog)
	adminAuthorized.GET(common.ContainerRemovePath, docker.RemoveContainer)

	adminAuthorized.GET(common.NodeLogPath, docker.GetNodeLog)

	adminAuthorized.POST(common.HealthListPath, health.SearchHealth)
	adminAuthorized.POST(common.EnableAlarmPath, health.EnableAlarm)
	adminAuthorized.POST(common.ConfigAlarmPath, health.ConfigAlarm)

	rpmAuthorized.GET(common.ContainerDockerRestartPath, docker.RestartContainer)
	rpmAuthorized.GET(common.ContainerShellPath, docker.Exec)

	rpmAuthorized.POST(common.ContainerLsPath, docker.ContainerLs)
	rpmAuthorized.POST(common.ContainerUploadPath, docker.ContainerUpload)
	rpmAuthorized.GET(common.ContainerDownloadPath, docker.ContainerDownload)
	rpmAuthorized.POST(common.ContainerRmPath, docker.ContainerRm)
	rpmAuthorized.POST(common.ContainerMkdirPath, docker.ContainerMkdir)
	rpmAuthorized.POST(common.ContainerRenamePath, docker.ContainerRename)

	adminAuthorized.POST(common.ContainerCreatePath, docker.CreateContainer)
	baseAuthorized.GET(common.ContainerInspectPath, docker.InspectContainer)

	adminAuthorized.POST(common.ConfigAddPath, config.AddConfig)
	adminAuthorized.GET(common.ConfigDeletePath, config.DeleteConfig)
	adminAuthorized.GET(common.ConfigGetPath, config.GetConfig)
	adminAuthorized.POST(common.ConfigSearchPath, config.SearchConfig)
	adminAuthorized.POST(common.ConfigUpdatePath, config.UpdateConfig)
	adminAuthorized.GET(common.ConfigRelationAppPath, config.FetchRelationApps)
	adminAuthorized.GET(common.AppFileDeletePath, app.DeleteAppFile)
	adminAuthorized.POST(common.AppFileAddPath, app.AddAppFile)

	baseAuthorized.GET(common.UserRolePath, user.ListRoles)
	baseAuthorized.POST(common.UserListPath, user.ListUser)
	baseAuthorized.GET(common.AppListPath, user.ListApp)
	baseAuthorized.GET(common.AppListByNodePath, user.ListAppByNode)
	baseAuthorized.POST(common.UserChangePasswordPath, user.ChangePassword)
	baseAuthorized.GET(common.HarborAppInfoPath, harbor.GetAppInfo)
	baseAuthorized.GET(common.HarborImagePaths, harbor.GetImagePaths)
	baseAuthorized.GET(common.AppContainerPath, app.FetchAppContainers)

	baseAuthorized.POST(common.UserDeployApplyPath, deploy.Apply)
	baseAuthorized.POST(common.UserDeployListPath, deploy.SearchDeploys)
	baseAuthorized.POST(common.UserDeploySearchPath, deploy.ApproveSearch)
	baseAuthorized.GET(common.UserDeployClosePath, deploy.CloseDeploy)
	baseAuthorized.GET(common.UserDeployPath, deploy.Deploy)
	baseAuthorized.GET(common.DeployNodeListPath, deploy.GetApplyNodeList)
	baseAuthorized.GET(common.DeployNodeLogPath, deploy.GetApplyNodeLog)
	baseAuthorized.POST(common.UserSearchPath, app.UserSearchApp)

	r.GET(common.AppHostPath, app.GetAppHosts)
	r.GET(common.AuthInfoPath, app.AuthInfo)
	r.POST(common.HarborWebhookPath, harbor.HandleWebhook)
}
