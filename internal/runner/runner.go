package runner

import (
	"context"
	"fmt"

	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"gopkg.in/yaml.v3"
)

// TypedRunner defines the contract for runners that accept typed configurations.
type TypedRunner[C any] interface {
	Run(
		requestContext context.Context,
		configuration C,
	) (metrics.Outcome, error)
}

// Task provides a common execution interface for the executor.
type Task interface {
	Run(requestContext context.Context) (metrics.Outcome, error)
}

// Definition decodes runner-specific YAML configuration into an executable task.
type Definition interface {
	Decode(configurationNode *yaml.Node) (Task, error)
}

// typedTask adapts a typed runner to the common Task interface.
type typedTask[C any] struct {
	configuration C
	runner        TypedRunner[C]
}

func (task *typedTask[C]) Run(
	requestContext context.Context,
) (metrics.Outcome, error) {
	return task.runner.Run(
		requestContext,
		task.configuration,
	)
}

// typedDefinition connects a configuration decoder with its corresponding runner.
type typedDefinition[C any] struct {
	decode func(*yaml.Node) (C, error)
	runner TypedRunner[C]
}

// NewDefinition creates a runner definition with its configuration decoder.
func NewDefinition[C any](
	decode func(*yaml.Node) (C, error),
	benchmarkRunner TypedRunner[C],
) (Definition, error) {
	if decode == nil {
		return nil, fmt.Errorf("runner configuration decoder cannot be nil")
	}

	if benchmarkRunner == nil {
		return nil, fmt.Errorf("benchmark runner cannot be nil")
	}

	return &typedDefinition[C]{
		decode: decode,
		runner: benchmarkRunner,
	}, nil
}

func (definition *typedDefinition[C]) Decode(
	configurationNode *yaml.Node,
) (Task, error) {
	// Decode the YAML configuration into the runner's specific configuration type.
	configuration, decodeError := definition.decode(configurationNode)
	if decodeError != nil {
		return nil, fmt.Errorf("decode runner configuration: %w", decodeError)
	}

	// Wrap the typed configuration and runner in the common Task interface.
	return &typedTask[C]{
		configuration: configuration,
		runner:        definition.runner,
	}, nil
}
