package config

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(filePath string) (Config, error) {
	var configuration Config

	fileContent, readError := os.ReadFile(filePath)
	if readError != nil {
		return Config{}, fmt.Errorf(
			"read configuration file: %w",
			readError,
		)
	}

	configurationDecoder := yaml.NewDecoder(
		bytes.NewReader(fileContent),
	)
	configurationDecoder.KnownFields(true)

	if decodeError := configurationDecoder.Decode(&configuration); decodeError != nil {
		return Config{}, fmt.Errorf(
			"decode configuration file: %w",
			decodeError,
		)
	}

	if validateError := configuration.Validate(); validateError != nil {
		return Config{}, fmt.Errorf(
			"validate configuration: %w",
			validateError,
		)
	}

	return configuration, nil
}
