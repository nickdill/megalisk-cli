package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Module struct {
	Image     string            `yaml:"image"`
	GitSource string            `yaml:"git_source"`
	Port      int               `yaml:"port"`
	Domain    string            `yaml:"domain"`
	Env       map[string]string `yaml:"env"`
}

type Config struct {
	Version string             `yaml:"version"`
	Name    string             `yaml:"name"`
	Type    string             `yaml:"type"`
	Modules map[string]*Module `yaml:"modules"`
}

func Load() (*Config, error) {
	path := "megalisk.yml"
	if _, err := os.Stat("megalisk.local.yml"); err == nil {
		path = "megalisk.local.yml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("could not parse %s: %w", path, err)
	}
	return &cfg, nil
}
