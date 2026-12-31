package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	presetpkg "github.com/deepesh-kumar-pandey/benchforge/internal/preset"
)

type presetCLIWriteError struct{}

func (presetCLIWriteError) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

type presetRunEngine struct {
	result         metricspkg.Report
	runError       error
	receivedConfig configpkg.BenchmarkConfig
	runCalls       int
}

func (engine *presetRunEngine) Run(
	requestContext context.Context,
	benchmarkConfig configpkg.BenchmarkConfig,
) (metricspkg.Report, error) {
	engine.runCalls++
	engine.receivedConfig = benchmarkConfig

	return engine.result, engine.runError
}

type presetRunReporter struct {
	reports     []metricspkg.Report
	reportError error
	reportCalls int
}

func (reporter *presetRunReporter) Report(
	reports []metricspkg.Report,
) error {
	reporter.reportCalls++
	reporter.reports = reports

	return reporter.reportError
}

func TestPresetCLIList(t *testing.T) {
	var output bytes.Buffer

	if err := NewPresetCLI(&output, nil, nil).List(); err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, expected := range []string{
		"ID",
		"NAME",
		"DESCRIPTION",
		"REQUESTS",
		"CONCURRENCY",
	} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("List() output missing %q:\n%s", expected, output.String())
		}
	}

	for _, item := range presetpkg.GetPresets() {
		if !strings.Contains(output.String(), item.ID) {
			t.Errorf("List() output missing preset %q:\n%s", item.ID, output.String())
		}
	}
}

func TestPresetCLIListNilOutput(t *testing.T) {
	if err := NewPresetCLI(nil, nil, nil).List(); err == nil {
		t.Fatal("List() expected error for nil output")
	}
}

func TestPresetCLIListWriteError(t *testing.T) {
	err := NewPresetCLI(presetCLIWriteError{}, nil, nil).List()
	if err == nil || !strings.Contains(err.Error(), "flush preset table") {
		t.Fatalf("List() error = %v, want flush error", err)
	}
}

func TestPresetCLIShow(t *testing.T) {
	var output bytes.Buffer

	if err := NewPresetCLI(&output, nil, nil).Show("http-burst"); err != nil {
		t.Fatalf("Show() error = %v", err)
	}

	for _, expected := range []string{
		"ID:          http-burst",
		"Name:        HTTP Burst",
		"Runner:      http",
		"Requests:    100",
		"Concurrency: 10",
		"Timeout:     30s",
	} {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("Show() output missing %q:\n%s", expected, output.String())
		}
	}
}

func TestPresetCLIShowUnknownPreset(t *testing.T) {
	err := NewPresetCLI(&bytes.Buffer{}, nil, nil).Show("missing-preset")
	if err == nil || !strings.Contains(err.Error(), "get preset") {
		t.Fatalf("Show() error = %v, want preset lookup error", err)
	}
}

func TestPresetCLIShowNilOutput(t *testing.T) {
	if err := NewPresetCLI(nil, nil, nil).Show("http-burst"); err == nil {
		t.Fatal("Show() expected error for nil output")
	}
}

func TestPresetCLIShowWriteError(t *testing.T) {
	err := NewPresetCLI(presetCLIWriteError{}, nil, nil).Show("http-burst")
	if err == nil || !strings.Contains(err.Error(), "write preset details") {
		t.Fatalf("Show() error = %v, want write error", err)
	}
}

func TestPresetCLIRun(t *testing.T) {
	engine := &presetRunEngine{}
	reporter := &presetRunReporter{}

	presetCLI := NewPresetCLI(
		&bytes.Buffer{},
		engine,
		reporter,
	)

	options := presetpkg.RunOptions{
		Target: "http://localhost:8080",
	}

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		options,
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if engine.runCalls != 1 {
		t.Errorf("engine Run() calls = %d, want 1", engine.runCalls)
	}

	if reporter.reportCalls != 1 {
		t.Errorf("reporter Report() calls = %d, want 1", reporter.reportCalls)
	}

	if len(reporter.reports) != 1 {
		t.Fatalf("reported results = %d, want 1", len(reporter.reports))
	}

	var runnerConfig struct {
		Target      string `yaml:"target"`
		Request     int    `yaml:"request"`
		Concurrency int    `yaml:"concurrency"`
		Timeout     string `yaml:"timeout"`
	}

	if err := engine.receivedConfig.Config.Decode(&runnerConfig); err != nil {
		t.Fatalf("decode received benchmark configuration: %v", err)
	}

	if runnerConfig.Target != options.Target {
		t.Errorf("target = %q, want %q", runnerConfig.Target, options.Target)
	}

	if runnerConfig.Request != 100 {
		t.Errorf("requests = %d, want 100", runnerConfig.Request)
	}

	if runnerConfig.Concurrency != 10 {
		t.Errorf("concurrency = %d, want 10", runnerConfig.Concurrency)
	}

	if runnerConfig.Timeout != "30s" {
		t.Errorf("timeout = %q, want 30s", runnerConfig.Timeout)
	}
}

func TestPresetCLIRunNilEngine(t *testing.T) {
	presetCLI := NewPresetCLI(
		&bytes.Buffer{},
		nil,
		&presetRunReporter{},
	)

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		presetpkg.RunOptions{Target: "http://localhost:8080"},
	)

	if err == nil || !strings.Contains(err.Error(), "benchmark engine") {
		t.Fatalf("Run() error = %v, want nil engine error", err)
	}
}

func TestPresetCLIRunNilReporter(t *testing.T) {
	presetCLI := NewPresetCLI(
		&bytes.Buffer{},
		&presetRunEngine{},
		nil,
	)

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		presetpkg.RunOptions{Target: "http://localhost:8080"},
	)

	if err == nil || !strings.Contains(err.Error(), "benchmark reporter") {
		t.Fatalf("Run() error = %v, want nil reporter error", err)
	}
}

func TestPresetCLIRunUnknownPreset(t *testing.T) {
	engine := &presetRunEngine{}
	reporter := &presetRunReporter{}

	presetCLI := NewPresetCLI(&bytes.Buffer{}, engine, reporter)

	err := presetCLI.Run(
		context.Background(),
		"missing-preset",
		presetpkg.RunOptions{Target: "http://localhost:8080"},
	)

	if err == nil || !strings.Contains(err.Error(), "get preset") {
		t.Fatalf("Run() error = %v, want preset lookup error", err)
	}

	if engine.runCalls != 0 {
		t.Errorf("engine Run() calls = %d, want 0", engine.runCalls)
	}
}

func TestPresetCLIRunInvalidConfiguration(t *testing.T) {
	engine := &presetRunEngine{}
	reporter := &presetRunReporter{}

	presetCLI := NewPresetCLI(&bytes.Buffer{}, engine, reporter)

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		presetpkg.RunOptions{},
	)

	if err == nil || !strings.Contains(err.Error(), "build preset configuration") {
		t.Fatalf("Run() error = %v, want configuration error", err)
	}

	if engine.runCalls != 0 {
		t.Errorf("engine Run() calls = %d, want 0", engine.runCalls)
	}
}

func TestPresetCLIRunEngineFailure(t *testing.T) {
	engine := &presetRunEngine{
		runError: errors.New("engine failed"),
	}
	reporter := &presetRunReporter{}

	presetCLI := NewPresetCLI(&bytes.Buffer{}, engine, reporter)

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		presetpkg.RunOptions{Target: "http://localhost:8080"},
	)

	if err == nil || !strings.Contains(err.Error(), "execute preset") {
		t.Fatalf("Run() error = %v, want engine error", err)
	}

	if reporter.reportCalls != 0 {
		t.Errorf("reporter Report() calls = %d, want 0", reporter.reportCalls)
	}
}

func TestPresetCLIRunReportingFailure(t *testing.T) {
	engine := &presetRunEngine{}
	reporter := &presetRunReporter{
		reportError: errors.New("reporting failed"),
	}

	presetCLI := NewPresetCLI(&bytes.Buffer{}, engine, reporter)

	err := presetCLI.Run(
		context.Background(),
		"http-burst",
		presetpkg.RunOptions{Target: "http://localhost:8080"},
	)

	if err == nil || !strings.Contains(err.Error(), "report preset results") {
		t.Fatalf("Run() error = %v, want reporting error", err)
	}
}
