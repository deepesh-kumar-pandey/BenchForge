
package runner

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/config"
	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
)

const defaultHTTPTimeout = 30 * time.Second

type HTTPRunner struct {
	client *http.Client
}

func NewHTTPRunner() *HTTPRunner {
	return &HTTPRunner{
		client: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

func (httpRunner *HTTPRunner) Run(requestContext context.Context, benchmarkConfig config.BenchmarkConfig) (metrics.Result, error) {
	if benchmarkConfig.Target == "" {
		return metrics.Result{}, fmt.Errorf("HTTP benchmark target cannot be empty")
	}

	if benchmarkConfig.Request <= 0 {
		return metrics.Result{}, fmt.Errorf("request count must be greater than zero")
	}

	if benchmarkConfig.Concurrency <= 0 {
		return metrics.Result{}, fmt.Errorf("concurrency must be greater than zero")
	}

	if error := requestContext.Err(); error != nil {
		return metrics.Result{}, fmt.Errorf("HTTP benchmark cancelled: %w", error)
	}

	collector := metrics.NewCollector()

	jobs := make(chan struct{}, benchmarkConfig.Concurrency)

	var workerWaitGroup sync.WaitGroup

	benchmarkStartTime := time.Now()

	workerWaitGroup.Add(benchmarkConfig.Concurrency)

	// Start the workers.
	for workerIndex := 0; workerIndex < benchmarkConfig.Concurrency; workerIndex++ {
		go func() {
			defer workerWaitGroup.Done()

			for range jobs {
				requestStartTime := time.Now()

				request, error := http.NewRequestWithContext(
					requestContext,
					http.MethodGet,
					benchmarkConfig.Target,
					nil,
				)

				if error != nil {
					collector.Add(metrics.Measurement{
						Latency:    time.Since(requestStartTime),
						Successful: false,
						Error:      error,
					})
					continue
				}

				response, error := httpRunner.client.Do(request)

				if error != nil {
					collector.Add(metrics.Measurement{
						Latency:    time.Since(requestStartTime),
						Successful: false,
						Error:      error,
					})
					continue
				}

				_, bodyError := io.Copy(io.Discard, response.Body)
				closeError := response.Body.Close()

				requestLatency := time.Since(requestStartTime)

				if bodyError != nil {
					collector.Add(metrics.Measurement{
						Latency:    requestLatency,
						Successful: false,
						Error:      bodyError,
					})
					continue
				}

				if closeError != nil {
					collector.Add(metrics.Measurement{
						Latency:    requestLatency,
						Successful: false,
						Error:      closeError,
					})
					continue
				}

				collector.Add(metrics.Measurement{
					Latency:    requestLatency,
					Successful: response.StatusCode >= 200 && response.StatusCode < 400,
				})
			}
		}()
	}

	// Dispatch jobs to available workers.
dispatch:
	for requestIndex := 0; requestIndex < benchmarkConfig.Request; requestIndex++ {
		select {
		case jobs <- struct{}{}:
		case <-requestContext.Done():
			break dispatch
		}
	}

	close(jobs)

	workerWaitGroup.Wait()

	if error := requestContext.Err(); error != nil {
		return metrics.Result{}, fmt.Errorf("HTTP benchmark cancelled: %w", error)
	}

	benchmarkDuration := time.Since(benchmarkStartTime)

	result, error := collector.Calculate(
		benchmarkConfig.Name,
		benchmarkDuration,
	)

	if error != nil {
		return metrics.Result{}, fmt.Errorf("calculate HTTP benchmark results: %w", error)
	}

	return result, nil
}
