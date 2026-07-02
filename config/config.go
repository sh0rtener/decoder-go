package config

import (
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Env  string     `yaml:"env"`
	Http HttpConfig `yaml:"http"`
}

type HttpConfig struct {
	Address string `yaml:"address"`
}

func MustLoad(path string) *Config {
	data, err := os.ReadFile(path)

	if err != nil {
		panic("Config file wasn't found")
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)

	if err != nil {
		panic("Something went wrong while reading a config file")
	}

	return &cfg
}
