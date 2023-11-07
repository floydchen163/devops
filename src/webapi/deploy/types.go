package deploy

type DeployForm struct {
	AppName      string `json:"appName" validate:"required"`
	ImageVersion string `json:"imageVersion" validate:"required"`
	Replicas     string `json:"replicas" validate:"required"`
	Description  string `json:"description" validate:"required,min=4,max=500"`
}
