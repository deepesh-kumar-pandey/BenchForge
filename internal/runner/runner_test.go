package runner

import (
	"context"
	"errors"
	"testing"

	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"gopkg.in/yaml.v3"
)

type testConfiguration struct {
	Target string
}

type testRunner struct {
	receivedConfiguration testConfiguration
}

func (benchmarkRunner *testRunner) Run(
	requestContext context.Context,
	configuration testConfiguration,
) (metrics.Outcome, error) {
	benchmarkRunner.receivedConfiguration = configuration

	return metrics.Outcome{
		Duration: 1,
	}, nil
}

func decodeTestConfiguration(
	configurationNode *yaml.Node,
) (testConfiguration, error) {
	var configuration testConfiguration

	if configurationNode == nil {
		return configuration, errors.New("configuration node cannot be nil")
	}

	decodeError := configurationNode.Decode(&configuration)
	if decodeError != nil {
		return configuration, decodeError
	}

	return configuration, nil
}

func TestNewDefinition(t *testing.T) {
	benchmarkRunner := &testRunner{}

	definition, definitionError := NewDefinition(
		decodeTestConfiguration,
		benchmarkRunner,
	)

	if definitionError != nil {
		t.Fatalf("unexpected error: %v", definitionError)
	}

	if definition == nil {
		t.Fatal("expected definition, got nil")
	}
}

func TestNewDefinitionNilDecoder(t *testing.T) {
	benchmarkRunner := &testRunner{}

	definition, definitionError := NewDefinition[testConfiguration](
		nil,
		benchmarkRunner,
	)

	if definitionError == nil {
		t.Fatal("expected error for nil decoder")
	}

	if definition != nil {
		t.Fatal("expected nil definition")
	}
}

func TestNewDefinitionNilRunner(t *testing.T) {
	definition, definitionError := NewDefinition[testConfiguration](
		decodeTestConfiguration,
		nil,
	)

	if definitionError == nil {
		t.Fatal("expected error for nil runner")
	}

	if definition != nil {
		t.Fatal("expected nil definition")
	}
}

func TestDefinitionDecode(t *testing.T) {
	benchmarkRunner := &testRunner{}

	definition, definitionError := NewDefinition(
		decodeTestConfiguration,
		benchmarkRunner,
	)

	if definitionError != nil {
		t.Fatalf("unexpected error: %v", definitionError)
	}

	configurationNode := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{
				Kind:  yaml.ScalarNode,
				Tag:   "!!str",
				Value: "target",
			},
			{
				Kind:  yaml.ScalarNode,
				Tag:   "!!str",
				Value: "http://localhost:8080",
			},
		},
	}

	task, decodeError := definition.Decode(configurationNode)
	if decodeError != nil {
		t.Fatalf("unexpected decode error: %v", decodeError)
	}

	if task == nil {
		t.Fatal("expected task, got nil")
	}

	outcome, runError := task.Run(context.Background())
	if runError != nil {
		t.Fatalf("unexpected run error: %v", runError)
	}

	if outcome.Duration != 1 {
		t.Errorf("expected duration 1, got %v", outcome.Duration)
	}

	if benchmarkRunner.receivedConfiguration.Target != "http://localhost:8080" {
		t.Errorf(
			"expected target http://localhost:8080, got %q",
			benchmarkRunner.receivedConfiguration.Target,
		)
	}
}

func TestDefinitionDecodeInvalidConfiguration(t *testing.T) {
	benchmarkRunner := &testRunner{}

	definition, definitionError := NewDefinition(
		decodeTestConfiguration,
		benchmarkRunner,
	)

	if definitionError != nil {
		t.Fatalf("unexpected error: %v", definitionError)
	}

	_, decodeError := definition.Decode(nil)
	if decodeError == nil {
		t.Fatal("expected error for nil configuration node")
	}
}
