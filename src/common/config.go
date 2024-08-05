package common

import (
	"devops/src/logger"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"sync"
)

type LocalConfig struct {
	Service          Service             `yaml:"service"`
	Health           Health              `yaml:"health"`
	Ding             Ding                `yaml:"ding"`
	Nacos            Nacos               `yaml:"nacos"`
	DeployDuringList []AllowDeployDuring `yaml:"allowDeployDuringList"`
}

type AllowDeployDuring struct {
	StartTime string `yaml:"startTime,omitempty"`
	EndTime   string `yaml:"endTime,omitempty"`
}

type Nacos struct {
	Address     string `yaml:"address"`
	NamespaceId string `yaml:"namespaceId"`
}

type Health struct {
	Url            string   `yaml:"url"`
	Check          bool     `yaml:"check"`
	DingTokens     []string `yaml:"dingTokens"`
	PhoneEnable    bool     `yaml:"phoneEnable"`
	PhoneReceivers []string `yaml:"phoneReceivers"`
}

type Ding struct {
	Tokens []string `yaml:"tokens"`
	Enable bool     `yaml:"enable"`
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
		yamlFile, err := ioutil.ReadFile(BootstrapPath)
		if err != nil {
			log.Error(err.Error())
		}
		err = yaml.Unmarshal(yamlFile, &doc)
		if err != nil {
			log.Error("yaml info from bootstrap.yml cause error:" + err.Error())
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
