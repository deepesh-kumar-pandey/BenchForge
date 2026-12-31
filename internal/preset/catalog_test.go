package preset

import (
	"testing"
)

func TestGetPresets(t *testing.T) {
	presets := GetPresets()

	if len(presets) != 4 {
		t.Fatalf("expected 4 presets, got %d", len(presets))
	}

	expectedIDs := []string{
		"http-burst",
		"http-load",
		"http-stress",
		"http-latency",
	}

	for index, expectedID := range expectedIDs {
		if presets[index].ID != expectedID {
			t.Errorf(
				"expected preset ID %q at index %d, got %q",
				expectedID,
				index,
				presets[index].ID,
			)
		}
	}
}

func TestGetPresetsReturnsCopy(t *testing.T) {
	presets := GetPresets()

	presets[0].Name = "Modified"

	originalPreset, err := GetPreset("http-burst")
	if err != nil {
		t.Fatalf("get original preset: %v", err)
	}

	if originalPreset.Name == "Modified" {
		t.Fatal("modifying returned presets should not modify the built-in catalog")
	}
}

func TestGetPreset(t *testing.T) {
	testCases := []struct {
		name         string
		id           string
		expectedName string
		expectError  bool
	}{
		{
			name:         "existing preset",
			id:           "http-burst",
			expectedName: "HTTP Burst",
		},
		{
			name:        "unknown preset",
			id:          "http-invalid",
			expectError: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := GetPreset(testCase.id)

			if testCase.expectError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.Name != testCase.expectedName {
				t.Errorf(
					"expected preset name %q, got %q",
					testCase.expectedName,
					result.Name,
				)
			}
		})
	}
}
