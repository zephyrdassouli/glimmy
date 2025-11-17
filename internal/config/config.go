// Package config provides configuration management functionality for Glimmy
//
// This package is pretty self explanatory ¯\_(ツ)_/¯
package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	// Gather configurations in yaml files
	Services struct {
		TemplatesDir string `yaml:"templates_dir"`
	} `yaml:"services"`
	Container struct {
		Runtime string `yaml:"runtime"`
	} `yaml:"container"`
}

func Load() (Config, error) {
	var cfg Config
	// Read the config file (hardcoded for now ^^)
	data, err := os.ReadFile(filepath.Clean("configs/config.yaml"))
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
