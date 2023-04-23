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

type WebConfig struct {
	Mysql Mysql `yaml:"mysql"`
	Harbor Harbor `yaml:"harbor"`
}

type Harbor struct {
	Url string `yaml:"url"`
	User string `yaml:"user"`
	Password string `yaml:"password"`
	Repository string `yaml:"repository"`
}

type ConfigService interface {
	GetSqlAddress() string
	GetSqlUser() string
	GetSqlPassword() string
	GetSqlDbName() string
	GetHarborUrl() string
	GetHarborUser() string
	GetHarborPassword() string
	GetHarborRepository() string
}

func (c *WebConfig) GetHarborRepository() string {
	return c.Harbor.Repository
}

func (c *WebConfig) GetHarborPassword() string {
	return c.Harbor.Password
}

func (c *WebConfig) GetHarborUser() string {
	return c.Harbor.User
}

func (c *WebConfig) GetHarborUrl() string {
	return c.Harbor.Url
}

func (c *WebConfig) GetSqlAddress() string {
	return c.Mysql.Address
}

func (c *WebConfig) GetSqlUser() string {
	return c.Mysql.User
}

func (c *WebConfig) GetSqlPassword() string {
	return c.Mysql.Password
}

func (c *WebConfig) GetSqlDbName() string {
	return c.Mysql.DbName
}

type Mysql struct {
	Address  string `yaml:"address"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DbName   string `yaml:"dbName"`
}

type ConfigHandler func(ConfigService)

var (
	webConfig     ConfigService
	configHandler ConfigHandler
	lock          sync.Mutex
)

func SetConfigHandler(handler ConfigHandler) {
	configHandler = handler
}

func GetWebConfigInstance() ConfigService {
	if webConfig != nil {
		return webConfig
	}
	lock.Lock()
	if webConfig != nil {
		return webConfig
	}
	defer lock.Unlock()
	init := fetchConfig()
	if init {
		return webConfig
	} else {
		//重试一次
		fetchConfig()
		return webConfig
	}
}

func fetchConfig() bool {
	log := logger.GetInstance()
	config := GetLocalConfigInstance()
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

	c := WebConfig{}
	err = yaml.Unmarshal([]byte(content), &c)
	webConfig = &c
	if err != nil {
		log.Error(fmt.Sprintf("parse nacos config error:\r\n%s", err.Error()))
		return false
	}

	configClient.ListenConfig(vo.ConfigParam{
		DataId:  config.Application.Name,
		Group:   config.Nacos.Group,
		Content: content,
		OnChange: func(namespace, group, dataId, data string) {
			err := yaml.Unmarshal([]byte(content), &webConfig)
			if err != nil {
				return
			}
			if configHandler != nil {
				configHandler(webConfig)
			}
		},
	})

	log.Info("fetch nacos content:" + content)
	return true
}
