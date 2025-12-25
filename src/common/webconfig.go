package common

import (
	"devops/src/logger"
	"fmt"
	"gopkg.in/yaml.v2"
	"io/ioutil"
	"strings"
	"sync"
)

type WebConfig struct {
	Mysql  Mysql    `yaml:"mysql"`
	Harbor Harbor   `yaml:"harbor"`
	Auth   AuthInfo `yaml:"auth,omitempty"`
}

type AuthInfo struct {
	Skip bool `yaml:"skip,omitempty"`
}

type Harbor struct {
	Url        string `yaml:"url"`
	User       string `yaml:"user"`
	Address    string `yaml:"address"`
	Password   string `yaml:"password"`
	Repository string `yaml:"repository"`
	HarborType bool   `yaml:"harborType"`
}

type ConfigService interface {
	GetSqlAddress() string
	GetSqlUser() string
	GetSqlPassword() string
	GetSqlDbName() string
	GetHarborUrl() string
	GetHarborAddress() string
	GetHarborUser() string
	GetHarborPassword() string
	GetHarborRepository() string
	GetHarborType() bool
	GetSkipAuth() bool
	SetSkipAuth(auth bool)
}

func (c *WebConfig) SetSkipAuth(skip bool) {
	c.Auth.Skip = skip
}

func (c *WebConfig) GetHarborRepository() string {
	return c.Harbor.Repository
}

func (c *WebConfig) GetSkipAuth() bool {
	return c.Auth.Skip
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

func (c *WebConfig) GetHarborType() bool {
	return c.Harbor.HarborType
}

func (c *WebConfig) GetHarborAddress() string {
	adr := c.Harbor.Address
	num := strings.Index(adr, "/")
	if num != -1 {
		adr = adr[0:num]
	}
	return adr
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
	lock1         sync.Mutex
)

func SetConfigHandler(handler ConfigHandler) {
	configHandler = handler
}

func GetWebConfigInstance() ConfigService {
	if webConfig != nil {
		return webConfig
	}
	lock1.Lock()
	if webConfig != nil {
		return webConfig
	}
	defer lock1.Unlock()
	init := fetchLocalConfig()
	if init {
		return webConfig
	} else {
		//重试一次
		fetchLocalConfig()
		return webConfig
	}
}

func fetchLocalConfig() bool {
	log := logger.GetInstance()
	yamlFile, err := ioutil.ReadFile(BootstrapPath)
	c := WebConfig{}
	err = yaml.Unmarshal(yamlFile, &c)
	webConfig = &c
	if err != nil {
		log.Error(fmt.Sprintf("parse nacosservice config error:\r\n%s", err.Error()))
		return false
	}

	return true
}
