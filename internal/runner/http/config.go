package http

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration represents a time.Duration that can be decoded from YAML strings.
type Duration time.Duration

func (duration *Duration) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return fmt.Errorf("timeout must be a duration string")
	}

	parsedDuration, parseError := time.ParseDuration(node.Value)
	if parseError != nil {
		return fmt.Errorf("invalid timeout duration: %w", parseError)
	}

	*duration = Duration(parsedDuration)

	return nil
}

type Config struct {
	Target      string   `yaml:"target"`
	Request     int      `yaml:"request"`
	Concurrency int      `yaml:"concurrency"`
	Timeout     Duration `yaml:"timeout"`
}

func (configuration Config) Validate() error {
	if strings.TrimSpace(configuration.Target) == "" {
		return fmt.Errorf("HTTP benchmark target cannot be empty")
	}

	parsedTarget, parseError := url.Parse(configuration.Target)
	if parseError != nil {
		return fmt.Errorf("HTTP benchmark target is invalid: %w", parseError)
	}

	if !parsedTarget.IsAbs() || parsedTarget.Hostname() == "" {
		return fmt.Errorf("HTTP benchmark target must be an absolute URL with a host")
	}

	switch strings.ToLower(parsedTarget.Scheme) {
	case "http", "https":
	default:
		return fmt.Errorf("HTTP benchmark target scheme must be http or https")
	}

	if configuration.Request <= 0 {
		return fmt.Errorf("request count must be greater than zero")
	}

	if configuration.Concurrency <= 0 {
		return fmt.Errorf("concurrency must be greater than zero")
	}

	if configuration.Timeout < 0 {
		return fmt.Errorf("HTTP benchmark timeout cannot be negative")
	}

	return nil
}
