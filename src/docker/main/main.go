package main

import (
	"context"
	"devops/src/common"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
	"os"
)

func main() {
	ctx := context.Background()
	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient("https://192.168.8.242:2375", "1.40", httpClient, map[string]string{})
	if err != nil {
		panic(err)
	}
	defer cli.Close()

	//reader, err := cli.ImagePull(ctx, "docker.io/library/alpine", types.ImagePullOptions{})
	//if err != nil {
	//	panic(err)
	//}
	//io.Copy(os.Stdout, reader)

	var portBindings = nat.PortMap{
		"9999/tcp": []nat.PortBinding{
			{
				HostIP:   "",
				HostPort: "9999",
			},
		},
	}
	resp, err := cli.ContainerCreate(ctx, &container.Config{
		Image: "alpine",
		Cmd:   []string{"sleep", "inf"},
		ExposedPorts: nat.PortSet{
			"9999/tcp": {},
		},
	}, &container.HostConfig{
		Binds: []string{
			"/home/lyzh/logs:/logs",
		},
		PortBindings: portBindings,
	}, nil, nil, "")
	if err != nil {
		panic(err)
	}

	if err := cli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		panic(err)
	}

	//statusCh, errCh := cli.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)
	//select {
	//case err := <-errCh:
	//	if err != nil {
	//		panic(err)
	//	}
	//case <-statusCh:
	//}

	out, err := cli.ContainerLogs(ctx, resp.ID, types.ContainerLogsOptions{ShowStdout: true})
	if err != nil {
		panic(err)
	}

	stdcopy.StdCopy(os.Stdout, os.Stderr, out)
}
