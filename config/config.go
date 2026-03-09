package config

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed config.yaml
var configData []byte

type MeiliSearch struct {
	URL      string `yaml:"url"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
}
type LLM struct {
	APIKey  string `yaml:"api_key"`
	BaseURL string `yaml:"base_url"`
}
type Config struct {
	MeiliSearch `yaml:"meili_search"`
	LLM         `yaml:"llm"`
}

var Cfg Config

func InitConfig() {
	if len(configData) == 0 {
		panic("Config file is empty or not embedded correctly")
	}
	if err := yaml.Unmarshal(configData, &Cfg); err != nil {
		panic(fmt.Sprintf("YAML Unmarshal file Error: %v", err))
	}
	fmt.Println("Config Init Successfully")
}
