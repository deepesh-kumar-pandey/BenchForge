package config

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

func DecodeStrict(configurationNode *yaml.Node, destination any) error {
	if configurationNode == nil || configurationNode.Kind == 0 {
		return fmt.Errorf("runner configuration cannot be empty")
	}

	var configurationBuffer bytes.Buffer

	configurationEncoder := yaml.NewEncoder(&configurationBuffer)

	if encodeError := configurationEncoder.Encode(configurationNode); encodeError != nil {
		return fmt.Errorf("encode runner configuration: %w", encodeError)
	}

	if closeError := configurationEncoder.Close(); closeError != nil {
		return fmt.Errorf("close runner configuration encoder: %w", closeError)
	}

	configurationDecoder := yaml.NewDecoder(&configurationBuffer)
	configurationDecoder.KnownFields(true)

	if decodeError := configurationDecoder.Decode(destination); decodeError != nil {
		return fmt.Errorf("decode runner configuration: %w", decodeError)
	}

	return nil
}
