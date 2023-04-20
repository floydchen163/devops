package model

import (
	"devops/src/logger"
	"fmt"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
	"gopkg.in/yaml.v2"
	"sync"
)

type ConfigHandler func(Mysql)

var (
	nacosConfig   ConfigDoc
	configHandler ConfigHandler
	lock          sync.Mutex
)

func SetConfigHandler(handler ConfigHandler) {
	configHandler = handler
}

func GetNacosConfig() ConfigDoc {
	if nacosConfig != (ConfigDoc{}) {
		return nacosConfig
	}
	lock.Lock()
	if nacosConfig != (ConfigDoc{}) {
		return nacosConfig
	}
	defer lock.Unlock()
	init := fetchConfig()
	if init {
		return nacosConfig
	} else {
		//重试一次
		fetchConfig()
		return nacosConfig
	}
}

func fetchConfig() bool {
	log := logger.GetInstance()
	config := GetInstance()
	clientConfig := constant.ClientConfig{
		NamespaceId:         config.Nacos.NamespaceId,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
	}
	serverConfig := constant.ServerConfig{
		IpAddr:      config.Nacos.Address,
		ContextPath: config.Nacos.Path,
		Port:        config.Nacos.Port,
	}

	var serverConfigs []constant.ServerConfig
	serverConfigs = append(serverConfigs, serverConfig)

	configClient, err := clients.NewConfigClient(
		vo.NacosClientParam{
			ClientConfig:  &clientConfig,
			ServerConfigs: serverConfigs,
		},
	)

	if err != nil {
		log.Error(fmt.Sprintf("create nacos config client cause error:\r\n%s", err.Error()))
		return false
	}

	content, err := configClient.GetConfig(vo.ConfigParam{
		DataId: config.Application.Name,
		Group:  config.Nacos.Group,
	})

	if err != nil {
		log.Error(fmt.Sprintf("get nacos cause error:\r\n%s", err.Error()))
		return false
	}

	err = yaml.Unmarshal([]byte(content), &nacosConfig)
	if err != nil {
		log.Error(fmt.Sprintf("parse nacos config error:\r\n%s", err.Error()))
		return false
	}

	configClient.ListenConfig(vo.ConfigParam{
		DataId:  config.Application.Name,
		Group:   config.Nacos.Group,
		Content: content,
		OnChange: func(namespace, group, dataId, data string) {
			err := yaml.Unmarshal([]byte(content), &nacosConfig)
			if err != nil {
				return
			}
			if configHandler != nil {
				configHandler(nacosConfig.Mysql)
			}
		},
	})

	log.Info("fetch nacos content:" + content)
	return true
}
