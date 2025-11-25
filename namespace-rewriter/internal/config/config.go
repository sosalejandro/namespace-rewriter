package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	RootDir       string `yaml:"rootDir"`
	SearchString  string `yaml:"searchString"`
	ReplaceString string `yaml:"replaceString"`
	LogPath       string `yaml:"logPath"` // Optional: path for log file
	Verbose       bool   `yaml:"verbose"` // Optional: if true, logs print to console
}

func LoadConfig(filePath string) (*Config, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var config Config
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Validate() error {
	if c.RootDir == "" {
		return fmt.Errorf("rootDir cannot be empty")
	}
	if c.SearchString == "" {
		return fmt.Errorf("searchString cannot be empty")
	}
	if c.ReplaceString == "" {
		return fmt.Errorf("replaceString cannot be empty")
	}
	return nil
}
