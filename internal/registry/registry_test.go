package registry

import (
	"testing"

	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
	"gopkg.in/yaml.v3"
)

type mockDefinition struct{}

func (definition *mockDefinition) Decode(
	configurationNode *yaml.Node,
) (runner.Task, error) {
	return nil, nil
}

func TestRegistryRegister(t *testing.T) {
	testCases := []struct {
		name        string
		runnerName  string
		definition  runner.Definition
		expectError bool
	}{
		{
			name:        "successful registration",
			runnerName:  "http",
			definition:  &mockDefinition{},
			expectError: false,
		},
		{
			name:        "empty runner name",
			runnerName:  "",
			definition:  &mockDefinition{},
			expectError: true,
		},
		{
			name:        "whitespace runner name",
			runnerName:  "   ",
			definition:  &mockDefinition{},
			expectError: true,
		},
		{
			name:        "nil definition",
			runnerName:  "http",
			definition:  nil,
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := NewRegistry()

			registrationError := registry.Register(
				testCase.runnerName,
				testCase.definition,
			)

			if (registrationError != nil) != testCase.expectError {
				t.Errorf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					registrationError,
				)
			}
		})
	}
}

func TestRegistryGet(t *testing.T) {
	testCases := []struct {
		name        string
		register    bool
		runnerName  string
		expectError bool
	}{
		{
			name:        "successful retrieval",
			register:    true,
			runnerName:  "http",
			expectError: false,
		},
		{
			name:        "unregistered runner",
			register:    false,
			runnerName:  "http",
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registry := NewRegistry()

			if testCase.register {
				registrationError := registry.Register(
					"http",
					&mockDefinition{},
				)

				if registrationError != nil {
					t.Fatalf(
						"failed to register definition: %v",
						registrationError,
					)
				}
			}

			definition, retrievalError := registry.Get(
				testCase.runnerName,
			)

			if (retrievalError != nil) != testCase.expectError {
				t.Errorf(
					"expected error: %t, got error: %v",
					testCase.expectError,
					retrievalError,
				)
			}

			if !testCase.expectError && definition == nil {
				t.Error("expected a registered definition, got nil")
			}
		})
	}
}

func TestRegistryDuplicateRegistration(t *testing.T) {
	registry := NewRegistry()

	firstDefinition := &mockDefinition{}
	secondDefinition := &mockDefinition{}

	registrationError := registry.Register("http", firstDefinition)
	if registrationError != nil {
		t.Fatalf(
			"unexpected error during first registration: %v",
			registrationError,
		)
	}

	registrationError = registry.Register("http", secondDefinition)

	if registrationError == nil {
		t.Fatal("expected duplicate registration error, got nil")
	}
}
