package model

import (
	"devops/src/logger"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"sync"
)

type Config struct {
	Nacos       Nacos       `yaml:"nacos"`
	Application Application `yaml:"application"`
	Service     Service     `yaml:"service"`
}

type Nacos struct {
	Address     string `yaml:"address"`
	Port        uint64 `yaml:"port,omitempty"`
	Path        string `yaml:"path"`
	NamespaceId string `yaml:"namespaceId"`
	Group       string `yaml:"group"`
}

type ConfigDoc struct {
	Mysql Mysql `yaml:"mysql"`
}

type Mysql struct {
	Address  string `yaml:"address"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DbName   string `yaml:"dbName"`
}

type Application struct {
	Name string `yaml:"name"`
}

type Service struct {
	Port string `yaml:"port"`
}

var (
	doc        Config
	configOnce sync.Once
)

func GetInstance() *Config {
	configOnce.Do(func() {
		log := logger.GetInstance()
		yamlFile, err := ioutil.ReadFile("./bootstrap.yml")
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
	GetInstance()
}
