package common

const (
	AUTHORIZATION             = "Authorization"
	RoleName                  = "roleName"
	AesDefaultSalt            = "Hell0Hap$(A.OO?|ejo*a^__^"
	ApplicationJson           = "application/json"
	ApplicationPatchJson      = "application/merge-patch+json"
	Accept                    = "Accept"
	ApplicationFormUrlEncoded = "application/x-www-form-urlencoded"
	ContentType               = "Content-Type"

	DefaultAdmin        = "ADMIN"
	DefaultRpm          = "RPM"
	DefaultOps          = "OPS"
	ContextUserId       = "userId"
	ContextRoleId       = "roleId"
	ContextRoleName     = "roleName"
	DefaultDeployments  = "deployments"
	DefaultStatefulSets = "statefulsets"
	DefaultPods         = "pods"
	DefaultOnePageSize  = "2000"
	DefaultTimeFormat   = "2006-01-02 15:04:05"
	BootstrapPath       = "./bootstrap.yml"
)

type DeployStatus int

const (
	applyCode   = 1
	approveCode = 2
	rejectCode  = 3
	cancelCode  = 4
	closeCode   = 5

	applyStatusShow   = "申请"
	approveStatusShow = "批准"
	rejectStatusShow  = "拒绝"
	cancelStatusShow  = "取消"
	closeStatusShow   = "关闭"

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
)

var (
	deployStatusMap = map[DeployStatus]int{
		Apply:   applyCode,
		Approve: approveCode,
		Reject:  rejectCode,
		Cancel:  cancelCode,
		Close:   closeCode,
	}

	deployStatusShowMap = map[DeployStatus]string{
		Apply:   applyStatusShow,
		Approve: approveStatusShow,
		Reject:  rejectStatusShow,
		Cancel:  cancelStatusShow,
		Close:   closeStatusShow,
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
