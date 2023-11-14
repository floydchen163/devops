package deploy

import (
	"devops/src/common"
	"fmt"
	"strings"
)

type DeployForm struct {
	AppName      string `json:"appName" validate:"required"`
	ImageVersion string `json:"imageVersion" validate:"required"`
	Replicas     string `json:"replicas" validate:"required"`
	Description  string `json:"description" validate:"required,min=4,max=500"`
}

func (form *DeployForm) GetImageVersion() string {
	image := form.ImageVersion
	address := common.GetWebConfigInstance().GetHarborAddress()
	idx := strings.Index(image, address)
	if idx == -1 {
		address = fmt.Sprintf("%s/%s", address, image)
	}

	return address
}
