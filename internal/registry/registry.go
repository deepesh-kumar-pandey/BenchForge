package registry

import (
	"fmt"
	"strings"
	"sync"

	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

type Registry struct {
	mutex       sync.RWMutex
	definitions map[string]runner.Definition
}

func NewRegistry() *Registry {
	return &Registry{
		definitions: make(map[string]runner.Definition),
	}
}

func (registry *Registry) Register(
	name string,
	definition runner.Definition,
) error {
	if registry == nil {
		return fmt.Errorf("registry cannot be nil")
	}

	normalizedName := strings.ToLower(strings.TrimSpace(name))

	if normalizedName == "" {
		return fmt.Errorf("runner definition name cannot be empty")
	}

	if definition == nil {
		return fmt.Errorf("runner definition cannot be nil")
	}

	registry.mutex.Lock()
	defer registry.mutex.Unlock()

	if registry.definitions == nil {
		registry.definitions = make(map[string]runner.Definition)
	}

	if _, exists := registry.definitions[normalizedName]; exists {
		return fmt.Errorf(
			"runner definition %q is already registered",
			normalizedName,
		)
	}

	registry.definitions[normalizedName] = definition

	return nil
}

func (registry *Registry) Get(
	name string,
) (runner.Definition, error) {
	if registry == nil {
		return nil, fmt.Errorf("registry cannot be nil")
	}

	normalizedName := strings.ToLower(strings.TrimSpace(name))

	if normalizedName == "" {
		return nil, fmt.Errorf("runner definition name cannot be empty")
	}

	registry.mutex.RLock()
	defer registry.mutex.RUnlock()

	definition, exists := registry.definitions[normalizedName]

	if !exists {
		return nil, fmt.Errorf(
			"runner definition %q is not registered",
			normalizedName,
		)
	}

	return definition, nil
}
