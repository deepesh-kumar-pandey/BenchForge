package cli

import (
	"context"
	"fmt"
	"io"
	"text/tabwriter"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	presetpkg "github.com/deepesh-kumar-pandey/benchforge/internal/preset"
	reporterpkg "github.com/deepesh-kumar-pandey/benchforge/internal/reporter"
)

type PresetCLI struct {
	output   io.Writer
	engine   benchmarkEngine
	reporter reporterpkg.Reporter
}

func NewPresetCLI(
	output io.Writer,
	benchmarkEngine benchmarkEngine,
	benchmarkReporter reporterpkg.Reporter,
) *PresetCLI {
	return &PresetCLI{
		output:   output,
		engine:   benchmarkEngine,
		reporter: benchmarkReporter,
	}
}

func (presetCLI *PresetCLI) List() error {
	if presetCLI.output == nil {
		return fmt.Errorf("preset CLI output cannot be nil")
	}

	presets := presetpkg.GetPresets()

	writer := tabwriter.NewWriter(
		presetCLI.output,
		0,
		0,
		2,
		' ',
		0,
	)

	if _, err := fmt.Fprintln(
		writer,
		"ID\tNAME\tDESCRIPTION\tREQUESTS\tCONCURRENCY",
	); err != nil {
		return fmt.Errorf("write preset table header: %w", err)
	}

	for _, selectedPreset := range presets {
		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%d\t%d\n",
			selectedPreset.ID,
			selectedPreset.Name,
			selectedPreset.Description,
			selectedPreset.Requests,
			selectedPreset.Concurrency,
		); err != nil {
			return fmt.Errorf("write preset table row: %w", err)
		}
	}

	if err := writer.Flush(); err != nil {
		return fmt.Errorf("flush preset table: %w", err)
	}

	return nil
}

func (presetCLI *PresetCLI) Show(id string) error {
	if presetCLI.output == nil {
		return fmt.Errorf("preset CLI output cannot be nil")
	}

	selectedPreset, err := presetpkg.GetPreset(id)
	if err != nil {
		return fmt.Errorf("get preset: %w", err)
	}

	_, err = fmt.Fprintf(
		presetCLI.output,
		"ID:          %s\n"+
			"Name:        %s\n"+
			"Description: %s\n"+
			"Runner:      %s\n"+
			"Requests:    %d\n"+
			"Concurrency: %d\n"+
			"Timeout:     %s\n",
		selectedPreset.ID,
		selectedPreset.Name,
		selectedPreset.Description,
		selectedPreset.Type,
		selectedPreset.Requests,
		selectedPreset.Concurrency,
		selectedPreset.Timeout,
	)
	if err != nil {
		return fmt.Errorf("write preset details: %w", err)
	}

	return nil
}

func (presetCLI *PresetCLI) Run(
	requestContext context.Context,
	id string,
	options presetpkg.RunOptions,
) error {
	if presetCLI.engine == nil {
		return fmt.Errorf("benchmark engine cannot be nil")
	}

	if presetCLI.reporter == nil {
		return fmt.Errorf("benchmark reporter cannot be nil")
	}

	selectedPreset, err := presetpkg.GetPreset(id)
	if err != nil {
		return fmt.Errorf("get preset: %w", err)
	}

	benchmarkConfig, err := presetpkg.BuildBenchmarkConfig(
		selectedPreset,
		options,
	)
	if err != nil {
		return fmt.Errorf("build preset configuration: %w", err)
	}

	result, err := presetCLI.engine.Run(
		requestContext,
		configpkg.BenchmarkConfig(benchmarkConfig),
	)
	if err != nil {
		return fmt.Errorf(
			"execute preset %q: %w",
			id,
			err,
		)
	}

	if err := presetCLI.reporter.Report(
		[]metricspkg.Report{result},
	); err != nil {
		return fmt.Errorf("report preset results: %w", err)
	}

	return nil
}
