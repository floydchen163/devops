package common

const (
	PrometheusMetricsPath          = "/ops/metrics"
	LoginPath                      = "/ops/user/login"
	StateInfoPath                  = "/ops/server/state"
	LogoutPath                     = "/ops/user/logout"
	AppHostPath                    = "/ops/app/hosts"
	AuthInfoPath                   = "/ops/auth/info"
	DeployApprovePath              = "/ops/deploy/approve"
	DeployRejectPath               = "/ops/deploy/reject"
	RollbackTagPath                = "/ops/app/getRollbackTags"
	DeployNodeListPath             = "/ops/deploy/nodeList"
	DeployNodeLogPath              = "/ops/deploy/nodeLog"
	UserDeployPath                 = "/ops/deploy/deploy"
	UserDeployClosePath            = "/ops/deploy/close"
	UserDeploySearchPath           = "/ops/deploy/approveSearch"
	UserDeployListPath             = "/ops/deploy/list"
	UserDeployApplyPath            = "/ops/deploy/apply"
	UserRolePath                   = "/ops/user/roles"
	UserListPath                   = "/ops/user/list"
	UserAddPath                    = "/ops/user/add"
	UserUpdatePath                 = "/ops/user/modify"
	UserDeletePath                 = "/ops/user/delete"
	UserChangeStatusPath           = "/ops/user/changeStatus"
	AppSearchPath                  = "/ops/app/search"
	UserSearchPath                 = "/ops/app/userSearch"
	AppUpdatePath                  = "/ops/app/modify"
	AppDeletePath                  = "/ops/app/delete"
	AppAddPath                     = "/ops/app/add"
	AppFileDeletePath              = "/ops/app-file/delete"
	AppFileAddPath                 = "/ops/app-file/add"
	AppHasSeqPath                  = "/ops/app/seq"
	AppRestartPath                 = "/ops/app/restart"
	AppRollbackPath                = "/ops/app/rollback"
	AppContainerPath               = "/ops/app/containers"
	AppTemplateEditPath            = "/ops/app-template/edit"
	AppTemplateGetPath             = "/ops/app-template/get"
	LineSearchPath                 = "/ops/line/search"
	LineAddPath                    = "/ops/line/add"
	LineUpdatePath                 = "/ops/line/modify"
	LineDeletePath                 = "/ops/line/delete"
	LineAppPath                    = "/ops/line/apps"
	LineUserPath                   = "/ops/line/user"
	LineNodePath                   = "/ops/line/node"
	LineDeployTimeConfigAddPath    = "/ops/line/addDeployTimeConfig"
	LineDeployTimeConfigDeletePath = "/ops/line/deleteDeployTimeConfig"
	LineDeployTimeConfigFetchPath  = "/ops/line/fetchDeployTimeConfigs"
	RuleSearchPath                 = "/ops/rule/search"
	RuleAddPath                    = "/ops/rule/addRule"
	RuleDeletePath                 = "/ops/rule/delete"
	AppListPath                    = "/ops/app/userList"
	AppListByNodePath              = "/ops/app/nodeList"
	UserChangePasswordPath         = "/ops/user/changePassword"
	HarborAppInfoPath              = "/ops/harbor/appInfo"
	HarborImagePaths               = "/ops/app/imagePaths"
	ContainerShellPath             = "/ops/shell/:containerId"
	NodeListPath                   = "/ops/node/list"
	AddNodePath                    = "/ops/node/add"
	ModifyNodePath                 = "/ops/node/modify"
	DeleteNodePath                 = "/ops/node/delete"
	NodeLogPath                    = "/ops/node/log"
	ContainerListPath              = "/ops/container/list"
	ContainerStartPath             = "/ops/container/start"
	ContainerStopPath              = "/ops/container/stop"
	ContainerDockerLogPath         = "/ops/container/logs"
	ContainerRemovePath            = "/ops/container/remove"
	ContainerCreatePath            = "/ops/container/create"
	ContainerDockerRestartPath     = "/ops/container/restart"
	ContainerInspectPath           = "/ops/container/inspect"
	ContainerLsPath                = "/ops/container/:id/ls"
	ContainerUploadPath            = "/ops/container/:id/upload"
	ContainerDownloadPath          = "/ops/container/:id/download"
	ContainerRmPath                = "/ops/container/:id/rm"
	ContainerMkdirPath             = "/ops/container/:id/mkdir"
	ContainerRenamePath            = "/ops/container/:id/rename"
	DockerApiVersion               = "1.40"
	DefaultCheckTimeout            = 8
	Enter                          = "\n"
	CheckSuccessStatus             = 1
	CheckFailStatus                = -1
	CheckRestartStatus             = -2
	HealthListPath                 = "/ops/health/list"
	EnableAlarmPath                = "/ops/health/enableAlarm"
	ConfigAlarmPath                = "/ops/health/configAlarm"
	ConfigAddPath                  = "/ops/config/add"
	ConfigUpdatePath               = "/ops/config/update"
	ConfigDeletePath               = "/ops/config/delete"
	ConfigSearchPath               = "/ops/config/search"
	ConfigRelationAppPath          = "/ops/config/apps"
	ConfigGetPath                  = "/ops/config/get"
	HarborWebhookPath              = "/ops/harbor/webhook"
)

const (
	AUTHORIZATION             = "Authorization"
	RoleName                  = "roleName"
	LoginTime                 = "LoginTime"
	AesDefaultSalt            = "Hell0Hap$(A.OO?|ejo*a^__^"
	ApplicationJson           = "application/json"
	ApplicationPatchJson      = "application/merge-patch+json"
	Accept                    = "Accept"
	ApplicationFormUrlEncoded = "application/x-www-form-urlencoded"
	ContentType               = "Content-Type"

	DefaultAdmin          = "ADMIN"
	DefaultAdminName      = "admin"
	DefaultRpm            = "RPM"
	DefaultOps            = "OPS"
	ContextUserId         = "userId"
	ContextRoleId         = "roleId"
	ContextRoleName       = "roleName"
	DefaultOnePageSize    = "2000"
	DefaultDateTimeFormat = "2006-01-02"
	DefaultTimeFormat     = "2006-01-02 15:04:05"
	DefaultHourTimeFormat = "15:04:05"
	DefaultMillTimeFormat = "2006-01-02 15:04:05.000"
	BootstrapPath         = "./bootstrap.yml"
)

type DeployStatus int

const (
	applyCode   = 1
	approveCode = 2
	rejectCode  = 3
	cancelCode  = 4
	closeCode   = 5
	failCode    = 6
	deploying   = 7

	applyStatusShow     = "申请"
	approveStatusShow   = "批准"
	rejectStatusShow    = "拒绝"
	cancelStatusShow    = "取消"
	closeStatusShow     = "关闭"
	failStatusShow      = "失败"
	deployingStatusShow = "发布中"

	// 申请
	Apply DeployStatus = applyCode
	// 批准
	Approve DeployStatus = approveCode
	// 拒绝
	Reject DeployStatus = rejectCode
	// 取消
	Cancel DeployStatus = cancelCode
	// 关闭
	Close DeployStatus = closeCode
	// 失败
	Fail DeployStatus = failCode
	// 发布中
	Deploying DeployStatus = deploying
)

var (
	deployStatusMap = map[DeployStatus]int{
		Apply:     applyCode,
		Approve:   approveCode,
		Reject:    rejectCode,
		Cancel:    cancelCode,
		Close:     closeCode,
		Fail:      failCode,
		Deploying: deploying,
	}

	deployStatusShowMap = map[DeployStatus]string{
		Apply:     applyStatusShow,
		Approve:   approveStatusShow,
		Reject:    rejectStatusShow,
		Cancel:    cancelStatusShow,
		Close:     closeStatusShow,
		Fail:      failStatusShow,
		Deploying: deployingStatusShow,
	}

	StatusMap = map[string]int{
		"created":    1,
		"restarting": 2,
		"running":    3,
		"removing":   4,
		"paused":     5,
		"exited":     6,
		"dead":       7,
	}
)

func GetDeployStatusCode(status DeployStatus) (int, bool) {
	code, exists := deployStatusMap[status]
	return code, exists
}

func GetDeployStatus(code int) (DeployStatus, bool) {
	var result DeployStatus = -1
	for k, v := range deployStatusMap {
		if v == code {
			result = k
			break
		}
	}

	if result == -1 {
		return 0, false
	}

	return result, true
}

func GetAllDeployStatus() []DeployStatus {
	var result []DeployStatus
	for k, _ := range deployStatusMap {
		kk := k
		result = append(result, kk)
	}

	return result
}

func GetDeployStatusShow(status DeployStatus) string {
	v, exists := deployStatusShowMap[status]
	if !exists {
		return ""
	}

	return v
}
