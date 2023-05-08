package common

const (
	AUTHORIZATION               = "Authorization"
	ROLE_NAME                   = "roleName"
	AES_DEFAULT_SALT            = "Hell0Hap$(A.OO?|ejo*a^__^"
	APPLICATION_JSON            = "application/json"
	APPLICATION_PATCH_JSON      = "application/merge-patch+json"
	ACCEPT                      = "Accept"
	APPLICATION_FORM_URLENCODED = "application/x-www-form-urlencoded"
	CONTENT_TYPE                = "Content-Type"
	DEFAULT_K8S_NAMESPACE       = "saas"

	DEFAULT_ADMIN = "ADMIN"
	DEFAULT_RMP   = "RPM"
	DEFAULT_OPS   = "OPS"
	ContextUserId = "userId"
	ContextRoleId = "roleId"
	ContextRoleName = "roleName"
)

type DeployStatus int

const (
	// 申请
	Apply DeployStatus = 1
	// 批准
	Approve DeployStatus = 2
	// 拒绝
	Reject DeployStatus = 3
	// 取消
	Cancel DeployStatus = 4
	// 关闭
	Close DeployStatus = 5
)
