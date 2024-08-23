package deploydao

import (
	"database/sql"
	"devops/src/common"
	"encoding/json"
	"strings"
	"time"
)

type DeployApply struct {
	Id               uint                `gorm:"primary_key;AUTO_INCREMENT"`
	AppName          string              `gorm:"type:varchar(60) not null"`
	FromImageVersion string              `gorm:"type:varchar(200) not null"`
	ImageVersion     string              `gorm:"type:varchar(200) not null"`
	FromReplicas     int64               `gorm:"type:int not null"`
	Replicas         int64               `gorm:"type:int not null"`
	ApplyId          uint                `gorm:"type:bigint(20) not null"`
	Description      string              `gorm:"type:text"`
	Status           common.DeployStatus `gorm:"type:tinyint(2)"`
	OperatorId       uint                `gorm:"type:bigint(20)"`
	PublishTime      *time.Time          `gorm:"type:datetime null"`
	RejectReason     sql.NullString      `gorm:"type:text"`
	GmtCreate        *time.Time          `gorm:"type:datetime not null"`
	GmtModified      *time.Time          `gorm:"type:datetime not null"`
	Resources        string              `gorm:"type:varchar(30) not null"`
}

type NodeApplyStatus struct {
	NodeId uint
	Status int
}

type DeployApplyExt struct {
	Id          uint
	NodeStatus  string
	Logs        string
	GmtCreate   *time.Time
	GmtModified *time.Time
}

func (d *DeployApplyExt) GetNodeStatus() ([]NodeApplyStatus, error) {
	nodeStatus := d.NodeStatus
	var nodeStatuses []NodeApplyStatus
	err := json.Unmarshal([]byte(nodeStatus), &nodeStatuses)
	if err != nil {
		return nil, err
	}
	return nodeStatuses, nil
}

func (d *DeployApplyExt) SetNodeStatus(s []NodeApplyStatus) (bool, error) {
	if len(s) <= 0 {
		return false, nil
	}
	nodeStatusesStr, err := json.Marshal(s)
	if err != nil {
		return false, err
	}

	d.NodeStatus = string(nodeStatusesStr)
	return true, nil
}

func (d *DeployApply) GetApprovalMsg(approval string) string {
	fromImage := d.FromImageVersion
	idx := strings.Index(fromImage, "/")
	if idx != -1 {
		fromImage = fromImage[idx+1:]
	}

	toImage := d.ImageVersion
	idx = strings.Index(toImage, "/")
	if idx != -1 {
		toImage = toImage[idx+1:]
	}
	var st strings.Builder
	st.WriteString("## 发布审批信息")
	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(d.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 老版本：")
	st.WriteString(fromImage)
	st.WriteString("\r\n")
	st.WriteString("#### 新版本：")
	st.WriteString(toImage)
	st.WriteString("\r\n")
	st.WriteString("#### 审批人：")
	st.WriteString(approval)
	st.WriteString("\r\n")
	st.WriteString("#### 审批时间：")
	st.WriteString(d.GmtModified.Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	return st.String()
}

func (d *DeployApply) GetApplyMsg(name string) string {
	fromImage := d.FromImageVersion
	idx := strings.Index(fromImage, "/")
	if idx != -1 {
		fromImage = fromImage[idx+1:]
	}

	toImage := d.ImageVersion
	idx = strings.Index(toImage, "/")
	if idx != -1 {
		toImage = toImage[idx+1:]
	}
	var st strings.Builder
	st.WriteString("## 发布申请信息")
	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(d.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 老版本：")
	st.WriteString(fromImage)
	st.WriteString("\r\n")
	st.WriteString("#### 新版本：")
	st.WriteString(toImage)
	st.WriteString("\r\n")
	st.WriteString("#### 申请人：")
	st.WriteString(name)
	st.WriteString("\r\n")
	st.WriteString("#### 申请时间：")
	st.WriteString(d.GmtCreate.Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	return st.String()
}

func (d *DeployApply) GetDeployMsg(success bool) string {
	fromImage := d.FromImageVersion
	idx := strings.Index(fromImage, "/")
	if idx != -1 {
		fromImage = fromImage[idx+1:]
	}

	toImage := d.ImageVersion
	idx = strings.Index(toImage, "/")
	if idx != -1 {
		toImage = toImage[idx+1:]
	}
	var st strings.Builder
	if success {
		st.WriteString("## <font color='green'>发布成功信息</font>")
	} else {
		st.WriteString("## <font color='red'>发布失败信息</font>")
	}

	st.WriteString("\r\n")
	st.WriteString("#### 应用名称：")
	st.WriteString(d.AppName)
	st.WriteString("\r\n")
	st.WriteString("#### 老版本：")
	st.WriteString(fromImage)
	st.WriteString("\r\n")
	st.WriteString("#### 新版本：")
	st.WriteString(toImage)
	st.WriteString("\r\n")
	st.WriteString("#### 完成时间：")
	st.WriteString(time.Now().Format(common.DefaultTimeFormat))
	st.WriteString("\r\n")
	return st.String()
}

func (d *DeployApply) GetImageName() string {
	//192.168.8.44:5000/online/notice:1.2.4.5
	version := d.ImageVersion
	idx := strings.LastIndex(version, ":")
	imageName := version[:idx]
	idx = strings.Index(imageName, "/")
	a := imageName[idx+1:]
	return a
}

func (d *DeployApply) GetVersion() string {
	//192.168.8.44:5000/online/notice:1.2.4.5
	version := d.ImageVersion
	idx := strings.LastIndex(version, ":")
	v := version[idx+1:]
	return v
}

func (d *DeployApply) GetFromVersion() string {
	images := strings.Split(d.FromImageVersion, ":")
	if len(images) <= 1 {
		return ""
	}
	return images[1]
}

func (d *DeployApply) IsApply() bool {
	return d.Status == common.Apply
}

func (d *DeployApply) IsApprove() bool {
	return d.Status == common.Approve || d.Status == common.Fail
}

func (d *DeployApply) IsDeploying() bool {
	return d.Status == common.Deploying
}
