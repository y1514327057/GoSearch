package config

import (
	_ "embed"
	"fmt"
	"time"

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
type Redis struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`
	MinIdleConns int           `yaml:"min_idle_conns"`
	DialTimeout  time.Duration `yaml:"dial_timeout"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}
type Config struct {
	MeiliSearch `yaml:"meili_search"`
	LLM         `yaml:"llm"`
	Redis       `yaml:"redis"`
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
