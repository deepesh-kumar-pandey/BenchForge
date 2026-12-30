package cli

import (
	"context"
	"fmt"

	configpkg "github.com/deepesh-kumar-pandey/benchforge/internal/config"
	metricspkg "github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	reporterpkg "github.com/deepesh-kumar-pandey/benchforge/internal/reporter"
)

type benchmarkEngine interface {
	Run(
		requestContext context.Context,
		benchmarkConfig configpkg.BenchmarkConfig,
	) (metricspkg.Report, error)
}

type CLI struct {
	configPath string
	engine     benchmarkEngine
	reporter   reporterpkg.Reporter
}

func NewCLI(
	configPath string,
	benchmarkEngine benchmarkEngine,
	benchmarkReporter reporterpkg.Reporter,
) *CLI {
	return &CLI{
		configPath: configPath,
		engine:     benchmarkEngine,
		reporter:   benchmarkReporter,
	}
}

func (cli *CLI) Run(requestContext context.Context) error {
	if cli.engine == nil {
		return fmt.Errorf("benchmark engine cannot be nil")
	}

	if cli.reporter == nil {
		return fmt.Errorf("benchmark reporter cannot be nil")
	}

	configuration, loadError := configpkg.Load(cli.configPath)
	if loadError != nil {
		return fmt.Errorf("load configuration: %w", loadError)
	}

	results := make([]metricspkg.Report, 0, len(configuration.Benchmarks))

	for _, benchmarkConfig := range configuration.Benchmarks {
		result, runError := cli.engine.Run(
			requestContext,
			benchmarkConfig,
		)
		if runError != nil {
			return fmt.Errorf(
				"execute benchmark %q: %w",
				benchmarkConfig.Name,
				runError,
			)
		}

		results = append(results, result)
	}

	reportError := cli.reporter.Report(results)
	if reportError != nil {
		return fmt.Errorf("report benchmark results: %w", reportError)
	}

	return nil
}
