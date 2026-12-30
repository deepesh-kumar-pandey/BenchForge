package http

import (
	"fmt"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"gopkg.in/yaml.v3"
)

func Decode(configurationNode *yaml.Node) (Config, error) {
	if configurationNode == nil || configurationNode.Kind == 0 {
		return Config{}, fmt.Errorf("HTTP benchmark configuration cannot be empty")
	}

	if configurationNode.Kind != yaml.MappingNode {
		return Config{}, fmt.Errorf("HTTP benchmark configuration must be a YAML mapping")
	}

	var configuration Config

	if decodeError := config.DecodeStrict(configurationNode, &configuration); decodeError != nil {
		return Config{}, fmt.Errorf("decode HTTP benchmark configuration: %w", decodeError)
	}

	if validationError := configuration.Validate(); validationError != nil {
		return Config{}, fmt.Errorf("validate HTTP benchmark configuration: %w", validationError)
	}

	return configuration, nil
}
