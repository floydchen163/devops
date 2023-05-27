package model

import (
	"devops/src/common"
	"devops/src/logger"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"sync"
)

type LocalConfig struct {
	Service    Service    `yaml:"service"`
	Kubesphere Kubesphere `yaml:"kubesphere"`
	Health     Health     `yaml:"health"`
	Ding       Ding       `yaml:"ding"`
}

type Kubesphere struct {
	Url       string `yaml:"url"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	Namespace string `yaml:"namespace"`
}

type Nacos struct {
	Address     string `yaml:"address"`
	Port        uint64 `yaml:"port,omitempty"`
	Path        string `yaml:"path"`
	NamespaceId string `yaml:"namespaceId"`
	Group       string `yaml:"group"`
}

type Health struct {
	Url string `yaml:"url"`
}

type Ding struct {
	Tokens []string `yaml:"tokens"`
}

type Service struct {
	Port string `yaml:"port"`
}

var (
	doc        LocalConfig
	configOnce sync.Once
)

func GetLocalConfigInstance() *LocalConfig {
	configOnce.Do(func() {
		log := logger.GetInstance()
		yamlFile, err := ioutil.ReadFile(common.BootstrapPath)
		if err != nil {
			log.Error(err.Error())
		}
		err = yaml.Unmarshal(yamlFile, &doc)
		if err != nil {
			log.Error("nacos info from bootstrap.yml cause error:" + err.Error())
		}

		_, err = yaml.Marshal(doc)
		if err != nil {
			log.Info("config:" + err.Error())
		}
	})
	return &doc
}

func init() {
	GetLocalConfigInstance()
}
