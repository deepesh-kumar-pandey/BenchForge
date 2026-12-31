package preset

import "fmt"

var builtInPresets = []Preset{
	{
		ID:          "http-burst",
		Name:        "HTTP Burst",
		Description: "Sends a concentrated burst of HTTP requests.",
		Type:        "http",
		Requests:    100,
		Concurrency: 10,
		Timeout:     "30s",
	},
	{
		ID:          "http-load",
		Name:        "HTTP Load",
		Description: "Measures HTTP performance under sustained concurrent load.",
		Type:        "http",
		Requests:    1000,
		Concurrency: 20,
		Timeout:     "30s",
	},
	{
		ID:          "http-stress",
		Name:        "HTTP Stress",
		Description: "Evaluates HTTP performance under high concurrency.",
		Type:        "http",
		Requests:    5000,
		Concurrency: 50,
		Timeout:     "30s",
	},
	{
		ID:          "http-latency",
		Name:        "HTTP Latency",
		Description: "Measures baseline HTTP response latency with sequential requests.",
		Type:        "http",
		Requests:    100,
		Concurrency: 1,
		Timeout:     "30s",
	},
}

func GetPresets() []Preset {
	presets := make([]Preset, len(builtInPresets))
	copy(presets, builtInPresets)

	return presets
}

func GetPreset(id string) (Preset, error) {
	for _, preset := range builtInPresets {
		if preset.ID == id {
			return preset, nil
		}
	}

	return Preset{}, fmt.Errorf("preset %q not found", id)
}
