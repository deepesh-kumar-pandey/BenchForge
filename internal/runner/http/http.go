package http

import (
	"context"
	"fmt"
	"io"
	nethttp "net/http"
	"sync"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

const defaultHTTPTimeout = 30 * time.Second

type HTTPRunner struct {
	client *nethttp.Client
}

// HTTPDetail stores HTTP-specific benchmark metrics.
type HTTPDetail struct {
	Counts          metrics.Counts
	DurationSummary metrics.DurationSummary
	Throughput      float64
}

func (detail HTTPDetail) RenderDetail(writer io.Writer) error {
	_, writeError := fmt.Fprintf(
		writer,
		"%d requests, %d successful, %d failed, %.2f req/s, avg %s, P50 %s, P95 %s, P99 %s",
		detail.Counts.Total,
		detail.Counts.Succeeded,
		detail.Counts.Failed,
		detail.Throughput,
		detail.DurationSummary.Mean,
		detail.DurationSummary.P50,
		detail.DurationSummary.P95,
		detail.DurationSummary.P99,
	)
	if writeError != nil {
		return fmt.Errorf("write HTTP detail: %w", writeError)
	}

	return nil
}

func (detail HTTPDetail) Kind() string {
	return "http"
}

func NewHTTPRunner() *HTTPRunner {
	return &HTTPRunner{
		client: &nethttp.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

func (httpRunner *HTTPRunner) Run(
	requestContext context.Context,
	configuration Config,
) (metrics.Outcome, error) {
	if requestContext == nil {
		return metrics.Outcome{}, fmt.Errorf(
			"HTTP benchmark context cannot be nil",
		)
	}

	if httpRunner == nil || httpRunner.client == nil {
		return metrics.Outcome{}, fmt.Errorf(
			"HTTP runner is not initialized",
		)
	}

	if validationError := configuration.Validate(); validationError != nil {
		return metrics.Outcome{}, validationError
	}

	if requestError := requestContext.Err(); requestError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"HTTP benchmark cancelled: %w",
			requestError,
		)
	}

	client := *httpRunner.client

	if configuration.Timeout > 0 {
		client.Timeout = time.Duration(configuration.Timeout)
	}

	collector := metrics.NewCollector()
	jobs := make(chan struct{}, configuration.Concurrency)

	var workerWaitGroup sync.WaitGroup
	workerWaitGroup.Add(configuration.Concurrency)

	benchmarkStartTime := time.Now()

	for workerIndex := 0; workerIndex < configuration.Concurrency; workerIndex++ {
		go func() {
			defer workerWaitGroup.Done()

			for range jobs {
				requestStartTime := time.Now()

				request, requestError := nethttp.NewRequestWithContext(
					requestContext,
					nethttp.MethodGet,
					configuration.Target,
					nil,
				)

				if requestError != nil {
					collector.Add(metrics.Measurement{
						Latency:    time.Since(requestStartTime),
						Successful: false,
						Error:      requestError,
					})
					continue
				}

				response, requestError := client.Do(request)

				if requestError != nil {
					collector.Add(metrics.Measurement{
						Latency:    time.Since(requestStartTime),
						Successful: false,
						Error:      requestError,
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
					Latency: requestLatency,
					Successful: response.StatusCode >= 200 &&
						response.StatusCode < 400,
				})
			}
		}()
	}

dispatch:
	for requestIndex := 0; requestIndex < configuration.Request; requestIndex++ {
		select {
		case jobs <- struct{}{}:
		case <-requestContext.Done():
			break dispatch
		}
	}

	close(jobs)
	workerWaitGroup.Wait()

	if requestError := requestContext.Err(); requestError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"HTTP benchmark cancelled: %w",
			requestError,
		)
	}

	benchmarkDuration := time.Since(benchmarkStartTime)

	counts, durationSummary, calculationError := collector.Calculate()
	if calculationError != nil {
		return metrics.Outcome{}, fmt.Errorf(
			"calculate HTTP benchmark results: %w",
			calculationError,
		)
	}

	var throughput float64

	if benchmarkDuration > 0 {
		throughput = float64(counts.Total) / benchmarkDuration.Seconds()
	}

	detail := HTTPDetail{
		Counts:          counts,
		DurationSummary: durationSummary,
		Throughput:      throughput,
	}

	return metrics.Outcome{
		Duration: benchmarkDuration,
		Detail:   detail,
	}, nil
}

// Compile-time check: ensure HTTPRunner implements the generic runner contract.
var _ runner.TypedRunner[Config] = (*HTTPRunner)(nil)
