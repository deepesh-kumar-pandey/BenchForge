package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(filePath string) (Config, error) {
	var configuration Config

	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration file: %w", err)
	}

	if err := yaml.Unmarshal(fileContent, &configuration); err != nil {
		return Config{}, fmt.Errorf("decode configuration file: %w", err)
	}

	if err := configuration.Validate(); err != nil {
		return Config{}, fmt.Errorf("validate configuration: %w", err)
	}

	return configuration, nil
}
