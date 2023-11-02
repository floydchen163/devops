package main

import (
	"context"
	"devops/src/common"
	"fmt"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"strconv"
	"time"
)

func main() {

	httpClient := common.GetHttpClientInstance()
	cli, err := client.NewClient("https://192.168.8.242:2375", common.DockerApiVersion, httpClient, map[string]string{})
	defer cli.Close()
	ctx := context.Background()

	imageUrl := "192.168.10.31/online/notice:1.2.4.5"
	_, err = cli.ImagePull(ctx, imageUrl, types.ImagePullOptions{})
	if err != nil {
		fmt.Println(fmt.Sprintf("pull image cause error:%v", err))
		return
	}

	publicPort := strconv.FormatInt(int64(9999), 10)
	var privatePort nat.Port = nat.Port(strconv.FormatInt(int64(9898), 10) + "/tcp")
	var portBindings = nat.PortMap{
		privatePort: []nat.PortBinding{
			{
				HostIP:   "",
				HostPort: publicPort,
			},
		},
	}

	exportPort := nat.PortSet{
		privatePort: {},
	}

	healthCheck := container.HealthConfig{
		Test:        []string{"CMD-SHELL", "/health_check_prod.sh"},
		Interval:    300 * time.Second,
		StartPeriod: 270 * time.Second,
		Timeout:     150 * time.Second,
		Retries:     2,
	}

	envs := []string{
		"INSTANCE=192.168.8.242:9898",
		"JAVA_OPTS=-server -Xmx1G -Xms1G",
		"ENVIRONMENT=pre",
		"APPLICATION=com.lyzh.zszy.notice",
		"PATH=/usr/bin:/usr/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/sbin:/bin:/usr/local/jdk1.8.0_381/bin",
		"LANG=C.UTF-8",
	}

	timeout := 60
	config := container.Config{
		Image:        imageUrl,
		StopTimeout:  &timeout,
		Healthcheck:  &healthCheck,
		Env:          envs,
		ExposedPorts: exportPort,
	}

	hostConfig := container.HostConfig{
		PortBindings: portBindings,
		NetworkMode:  "host",
		RestartPolicy: container.RestartPolicy{
			Name:              "always",
			MaximumRetryCount: 0,
		},
	}
	resp, err := cli.ContainerCreate(ctx, &config, &hostConfig, nil, nil, "notice")
	if err != nil {
		fmt.Println(fmt.Sprintf("create container cause error:%v", err))
		return
	}

	err = cli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{})
	if err != nil {
		fmt.Println(fmt.Sprintf("start container cause error:%v", err))
		return
	}
}
