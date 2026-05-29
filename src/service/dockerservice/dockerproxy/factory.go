package dockerproxy

import (
	"devops/src/dao/nodedao"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"io"
)

type Operator interface {
	Start(id string) (bool, error)
	Stop(id string) (bool, error)
	Remove(id string) (bool, error)
	GetLogs(id string) (string, error)
	Restart(id string) (bool, error)
	List(name string) ([]types.Container, error)
	PullImage(imageUrl string) (io.ReadCloser, error)
	Create(config *container.Config, hostConfig *container.HostConfig, containerName string) (*container.CreateResponse, error)
	Inspect(id string) (*types.ContainerJSON, error)
	Info() (*types.Info, error)
	Exec(idOrName string) (string, *types.HijackedResponse, *client.Client, error)
	RemoveImage(imageID string) ([]types.ImageDeleteResponseItem, error)
	CopyToContainer(container string, dir, filename, content string) (bool, error)
	GetImageList() ([]types.ImageSummary, error)
	ImagePrune() (*types.ImagesPruneReport, error)
	ExecResize(execId string, cols, rows uint) error
	CopyFromContainer(container, path string) (io.ReadCloser, error)
	ExecCommand(containerId string, cmd ...string) (string, error)
}

func CreateOperator(url string) Operator {
	var operator Operator
	operator = &DockerOperator{
		url: url,
	}

	return operator
}

func CreateOperatorWithClient(client *client.Client) Operator {
	var operator Operator
	operator = &DockerOperator{
		Client: client,
	}

	return operator
}

func CreateOperatorByNodeId(nodeId uint) (Operator, error) {
	node, err := nodedao.FetchNode(nodeId)
	if err != nil {
		return nil, err
	}

	return CreateOperator(node.Url), nil
}
