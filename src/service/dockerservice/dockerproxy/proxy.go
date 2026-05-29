package dockerproxy

import (
	"archive/tar"
	"bytes"
	"context"
	"devops/src/common"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"go.uber.org/zap/buffer"
	"io"
)

type DockerOperator struct {
	url    string
	Client *client.Client
}

func (d *DockerOperator) getClient() (*client.Client, error) {
	url := d.url
	dockerClient := d.Client
	if dockerClient != nil {
		return dockerClient, nil
	}
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient(url, common.DockerApiVersion, httpClient, map[string]string{})
	return cli, err
}

func (d *DockerOperator) ImagePrune() (*types.ImagesPruneReport, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	result, err := client.ImagesPrune(ctx, filters.NewArgs(filters.Arg("dangling", "false")))
	return &result, err
}

func (d *DockerOperator) GetImageList() ([]types.ImageSummary, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	images, err := client.ImageList(ctx, types.ImageListOptions{
		All: true,
	})
	if err != nil {
		return nil, err
	}

	return images, nil
}

func (d *DockerOperator) Start(id string) (bool, error) {
	client, err := d.getClient()
	if err != nil {
		return false, err
	}

	defer client.Close()
	ctx := context.Background()
	err = client.ContainerStart(ctx, id, types.ContainerStartOptions{})
	if err != nil {
		return false, err
	}

	return true, nil
}

func (d *DockerOperator) Info() (*types.Info, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	result, err := client.Info(ctx)
	return &result, err
}

func (d *DockerOperator) Stop(id string) (bool, error) {
	client, err := d.getClient()
	if err != nil {
		return false, err
	}

	defer client.Close()
	ctx := context.Background()
	timeout := 20
	err = client.ContainerStop(ctx, id, container.StopOptions{
		Timeout: &timeout,
	})
	//resp, errCh := client.ContainerWait(ctx, id, container.WaitConditionNotRunning)
	//select {
	//case err := <-errCh:
	//	if err != nil {
	//		if err.Error() == "" {
	//			return false, common.OpsError("请求取消")
	//		}
	//		return false, err
	//	}
	//case status := <-resp:
	//	if status.Error != nil {
	//		return false, common.OpsError(status.Error.Message)
	//	}
	//	return true, nil
	//}

	if err != nil {
		return false, err
	}
	return true, nil
}

func (d *DockerOperator) Remove(id string) (bool, error) {
	client, err := d.getClient()
	if err != nil {
		return false, err
	}

	defer client.Close()
	ctx := context.Background()
	err = client.ContainerRemove(ctx, id, types.ContainerRemoveOptions{
		Force: true,
	})
	if err != nil {
		resp, errCh := client.ContainerWait(ctx, id, container.WaitConditionRemoved)
		select {
		case err := <-errCh:
			if err != nil {
				if err.Error() == "" {
					return false, common.OpsError("请求取消")
				}
				return false, err
			}
		case status := <-resp:
			if status.Error != nil {
				return false, common.OpsError(status.Error.Message)
			}
			return true, nil
		}
		return false, err
	}

	return true, nil
}

func (d *DockerOperator) GetLogs(id string) (string, error) {
	client, err := d.getClient()
	if err != nil {
		return "", err
	}

	defer client.Close()
	ctx := context.Background()

	reader, err := client.ContainerLogs(ctx, id, types.ContainerLogsOptions{ShowStdout: true, Tail: "1000"})
	if err != nil {
		return "", err
	}
	var writer io.Writer = new(buffer.Buffer)
	stdcopy.StdCopy(writer, writer, reader)
	buff, _ := writer.(*buffer.Buffer)
	return buff.String(), nil
}

func (d *DockerOperator) Restart(id string) (bool, error) {
	client, err := d.getClient()
	if err != nil {
		return false, err
	}

	defer client.Close()
	ctx := context.Background()
	err = client.ContainerRestart(ctx, id, container.StopOptions{})
	if err != nil {
		return false, err
	}

	return true, nil
}

func (d *DockerOperator) List(name string) ([]types.Container, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	var listOption types.ContainerListOptions
	if name != "" {
		listOption = types.ContainerListOptions{
			All: true,
			Filters: filters.NewArgs(filters.KeyValuePair{
				Key:   "name",
				Value: fmt.Sprintf("^%s$", name),
			}),
		}
	} else {
		listOption = types.ContainerListOptions{
			All: true,
		}
	}

	return client.ContainerList(ctx, listOption)
}

func (d *DockerOperator) PullImage(imageUrl string) (io.ReadCloser, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	webConfig := common.GetWebConfigInstance()
	isHarborType := webConfig.GetHarborType()
	options := types.ImagePullOptions{}
	if isHarborType {
		user, passwd := webConfig.GetHarborUser(), webConfig.GetHarborPassword()
		authConfig := types.AuthConfig{
			Username: user,
			Password: passwd,
		}
		authJSON, err := json.Marshal(authConfig)
		if err == nil {
			authBase64 := base64.URLEncoding.EncodeToString(authJSON)
			options.RegistryAuth = authBase64
		}
	}
	return client.ImagePull(ctx, imageUrl, options)
}

func (d *DockerOperator) RemoveImage(imageID string) ([]types.ImageDeleteResponseItem, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	return client.ImageRemove(ctx, imageID, types.ImageRemoveOptions{})
}

func (d *DockerOperator) Create(config *container.Config, hostConfig *container.HostConfig, containerName string) (*container.CreateResponse, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	r, err := client.ContainerCreate(ctx, config, hostConfig, nil, nil, containerName)
	return &r, err
}

func (d *DockerOperator) Inspect(id string) (*types.ContainerJSON, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()

	c, err := client.ContainerInspect(ctx, id)
	return &c, err
}

func (d *DockerOperator) Exec(idOrName string) (string, *types.HijackedResponse, *client.Client, error) {
	client, err := d.getClient()
	if err != nil {
		return "", nil, nil, err
	}

	ctx := context.Background()
	config := types.ExecConfig{
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          true,
		Cmd:          []string{"sh"},
		Privileged:   true,
	}
	c, err := client.ContainerExecCreate(ctx, idOrName, config)
	if err != nil {
		return "", nil, client, err
	}

	execId := c.ID
	startCheck := types.ExecStartCheck{
		Tty:    true,
		Detach: false,
	}
	resp, err := client.ContainerExecAttach(ctx, execId, startCheck)
	return execId, &resp, client, err
}

func (d *DockerOperator) ExecResize(execId string, cols, rows uint) error {
	client, err := d.getClient()
	if err != nil {
		return err
	}

	defer client.Close()
	ctx := context.Background()
	return client.ContainerExecResize(ctx, execId, types.ResizeOptions{Height: rows, Width: cols})
}

func (d *DockerOperator) CopyFromContainer(container, path string) (io.ReadCloser, error) {
	client, err := d.getClient()
	if err != nil {
		return nil, err
	}

	defer client.Close()
	ctx := context.Background()
	reader, _, err := client.CopyFromContainer(ctx, container, path)
	return reader, err
}

func (d *DockerOperator) ExecCommand(containerId string, cmd ...string) (string, error) {
	client, err := d.getClient()
	if err != nil {
		return "", err
	}

	defer client.Close()
	ctx := context.Background()

	config := types.ExecConfig{
		AttachStdin:  false,
		AttachStdout: true,
		AttachStderr: true,
		Tty:          false,
		Cmd:          cmd,
		Privileged:   true,
	}
	c, err := client.ContainerExecCreate(ctx, containerId, config)
	if err != nil {
		return "", err
	}

	resp, err := client.ContainerExecAttach(ctx, c.ID, types.ExecStartCheck{})
	if err != nil {
		return "", err
	}
	defer resp.Close()

	var buf bytes.Buffer
	_, err = stdcopy.StdCopy(&buf, &buf, resp.Reader)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (d *DockerOperator) CopyToContainer(container string, dir, filename, content string) (bool, error) {
	client, err := d.getClient()
	if err != nil {
		return false, err
	}

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	defer tw.Close()
	err = tw.WriteHeader(&tar.Header{
		Name: filename,            // filename
		Mode: 0777,                // permissions
		Size: int64(len(content)), // filesize
	})
	if err != nil {
		return false, err
	}
	tw.Write([]byte(content))
	defer client.Close()
	ctx := context.Background()
	err = client.CopyToContainer(ctx, container, dir, &buf, types.CopyToContainerOptions{
		AllowOverwriteDirWithFile: true,
	})
	if err != nil {
		return false, err
	}

	return true, nil
}
