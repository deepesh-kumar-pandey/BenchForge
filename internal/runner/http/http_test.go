package http

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/deepesh-kumar-pandey/benchforge/internal/metrics"
	"github.com/deepesh-kumar-pandey/benchforge/internal/runner"
)

func TestHTTPRunnerRun(t *testing.T) {
	testCases := []struct {
		name               string
		statusCode         int
		expectedSuccessful int64
		expectedFailed     int64
	}{
		{
			name:               "successful HTTP response",
			statusCode:         http.StatusOK,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "redirect response",
			statusCode:         http.StatusFound,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "created response",
			statusCode:         http.StatusCreated,
			expectedSuccessful: 5,
			expectedFailed:     0,
		},
		{
			name:               "failed HTTP response",
			statusCode:         http.StatusInternalServerError,
			expectedSuccessful: 0,
			expectedFailed:     5,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(
					responseWriter http.ResponseWriter,
					request *http.Request,
				) {
					responseWriter.WriteHeader(testCase.statusCode)
				}),
			)
			defer server.Close()

			httpRunner := NewHTTPRunner()

			configuration := Config{
				Target:      server.URL,
				Request:     5,
				Concurrency: 2,
			}

			outcome, runError := httpRunner.Run(
				context.Background(),
				configuration,
			)

			if runError != nil {
				t.Fatalf("unexpected error: %v", runError)
			}

			detail, validDetail := outcome.Detail.(HTTPDetail)
			if !validDetail {
				t.Fatalf("expected HTTPDetail, got %T", outcome.Detail)
			}

			if detail.Counts.Total != 5 {
				t.Errorf("expected 5 total requests, got %d", detail.Counts.Total)
			}

			if detail.Counts.Succeeded != testCase.expectedSuccessful {
				t.Errorf(
					"expected %d successful requests, got %d",
					testCase.expectedSuccessful,
					detail.Counts.Succeeded,
				)
			}

			if detail.Counts.Failed != testCase.expectedFailed {
				t.Errorf(
					"expected %d failed requests, got %d",
					testCase.expectedFailed,
					detail.Counts.Failed,
				)
			}

			if outcome.Duration <= 0 {
				t.Error("expected positive benchmark duration")
			}
		})
	}
}

func TestHTTPRunnerRunValidation(t *testing.T) {
	testCases := []struct {
		name           string
		httpRunner     *HTTPRunner
		requestContext context.Context
		configuration  Config
		expectedError  string
	}{
		{
			name:           "nil context",
			httpRunner:     NewHTTPRunner(),
			requestContext: nil,
			configuration: Config{
				Target:      "http://localhost:8080",
				Request:     1,
				Concurrency: 1,
			},
			expectedError: "HTTP benchmark context cannot be nil",
		},
		{
			name:           "nil HTTP runner",
			httpRunner:     nil,
			requestContext: context.Background(),
			configuration: Config{
				Target:      "http://localhost:8080",
				Request:     1,
				Concurrency: 1,
			},
			expectedError: "HTTP runner is not initialized",
		},
		{
			name:           "nil HTTP client",
			httpRunner:     &HTTPRunner{},
			requestContext: context.Background(),
			configuration: Config{
				Target:      "http://localhost:8080",
				Request:     1,
				Concurrency: 1,
			},
			expectedError: "HTTP runner is not initialized",
		},
		{
			name:           "invalid configuration",
			httpRunner:     NewHTTPRunner(),
			requestContext: context.Background(),
			configuration:  Config{},
			expectedError:  "HTTP benchmark target cannot be empty",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := testCase.httpRunner.Run(
				testCase.requestContext,
				testCase.configuration,
			)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if err.Error() != testCase.expectedError {
				t.Errorf(
					"expected error %q, got %q",
					testCase.expectedError,
					err.Error(),
				)
			}
		})
	}
}

func TestHTTPRunnerRunTimeout(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
			time.Sleep(100 * time.Millisecond)
			responseWriter.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      server.URL,
		Request:     1,
		Concurrency: 1,
		Timeout:     Duration(10 * time.Millisecond),
	}

	outcome, runError := httpRunner.Run(
		context.Background(),
		configuration,
	)

	if runError != nil {
		t.Fatalf("unexpected runner error: %v", runError)
	}

	detail, validDetail := outcome.Detail.(HTTPDetail)
	if !validDetail {
		t.Fatalf("expected HTTPDetail, got %T", outcome.Detail)
	}

	if detail.Counts.Total != 1 {
		t.Errorf("expected 1 total request, got %d", detail.Counts.Total)
	}

	if detail.Counts.Failed != 1 {
		t.Errorf("expected 1 failed request, got %d", detail.Counts.Failed)
	}

	if detail.Counts.Succeeded != 0 {
		t.Errorf("expected 0 successful requests, got %d", detail.Counts.Succeeded)
	}
}

func TestHTTPRunnerCancellation(t *testing.T) {
	requestContext, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      "http://localhost:8080",
		Request:     10,
		Concurrency: 2,
	}

	outcome, runError := httpRunner.Run(
		requestContext,
		configuration,
	)

	if runError == nil {
		t.Fatal("expected cancellation error, got nil")
	}

	if outcome != (metrics.Outcome{}) {
		t.Errorf("expected empty outcome after cancellation, got %+v", outcome)
	}
}

func TestHTTPRunnerActiveCancellation(t *testing.T) {
	requestStarted := make(chan struct{}, 1)

	server := httptest.NewServer(
		http.HandlerFunc(func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
			requestStarted <- struct{}{}
			<-request.Context().Done()
		}),
	)
	defer server.Close()

	requestContext, cancelRequest := context.WithCancel(context.Background())
	defer cancelRequest()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      server.URL,
		Request:     10,
		Concurrency: 1,
	}

	type runResult struct {
		outcome  metrics.Outcome
		runError error
	}

	runFinished := make(chan runResult, 1)

	go func() {
		outcome, runError := httpRunner.Run(requestContext, configuration)

		runFinished <- runResult{
			outcome:  outcome,
			runError: runError,
		}
	}()

	select {
	case <-requestStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("HTTP request did not start")
	}

	cancelRequest()

	select {
	case completedRun := <-runFinished:
		if completedRun.runError == nil {
			t.Fatal("expected cancellation error, got nil")
		}

		if completedRun.outcome != (metrics.Outcome{}) {
			t.Errorf(
				"expected empty outcome after cancellation, got %+v",
				completedRun.outcome,
			)
		}

	case <-time.After(5 * time.Second):
		t.Fatal("HTTP runner did not stop after cancellation")
	}
}

func TestHTTPRunnerConcurrency(t *testing.T) {
	const requestCount = 20
	const concurrencyLimit = 5

	var mutex sync.Mutex

	currentRequests := 0
	maximumConcurrentRequests := 0

	server := httptest.NewServer(
		http.HandlerFunc(func(
			responseWriter http.ResponseWriter,
			request *http.Request,
		) {
			mutex.Lock()

			currentRequests++

			if currentRequests > maximumConcurrentRequests {
				maximumConcurrentRequests = currentRequests
			}

			mutex.Unlock()

			time.Sleep(50 * time.Millisecond)

			mutex.Lock()
			currentRequests--
			mutex.Unlock()

			responseWriter.WriteHeader(http.StatusOK)
		}),
	)
	defer server.Close()

	httpRunner := NewHTTPRunner()

	configuration := Config{
		Target:      server.URL,
		Request:     requestCount,
		Concurrency: concurrencyLimit,
	}

	outcome, runError := httpRunner.Run(
		context.Background(),
		configuration,
	)

	if runError != nil {
		t.Fatalf("unexpected error: %v", runError)
	}

	detail, validDetail := outcome.Detail.(HTTPDetail)
	if !validDetail {
		t.Fatalf("expected HTTPDetail, got %T", outcome.Detail)
	}

	if detail.Counts.Total != requestCount {
		t.Errorf("expected %d requests, got %d", requestCount, detail.Counts.Total)
	}

	if outcome.Duration <= 0 {
		t.Error("expected positive benchmark duration")
	}

	mutex.Lock()
	defer mutex.Unlock()

	if maximumConcurrentRequests > concurrencyLimit {
		t.Errorf(
			"expected maximum concurrency <= %d, got %d",
			concurrencyLimit,
			maximumConcurrentRequests,
		)
	}

	if maximumConcurrentRequests != concurrencyLimit {
		t.Errorf(
			"expected maximum concurrency to reach %d, got %d",
			concurrencyLimit,
			maximumConcurrentRequests,
		)
	}
}

func TestHTTPDetailRenderDetail(t *testing.T) {
	detail := HTTPDetail{
		Counts: metrics.Counts{
			Total:     100,
			Succeeded: 95,
			Failed:    5,
		},
		DurationSummary: metrics.DurationSummary{
			Mean: 10 * time.Millisecond,
			P50:  8 * time.Millisecond,
			P95:  20 * time.Millisecond,
			P99:  25 * time.Millisecond,
		},
		Throughput: 250.50,
	}

	var output bytes.Buffer

	renderError := detail.RenderDetail(&output)
	if renderError != nil {
		t.Fatalf("unexpected rendering error: %v", renderError)
	}

	expectedValues := []string{
		"100 requests",
		"95 successful",
		"5 failed",
		"250.50 req/s",
		"avg",
		"P50",
		"P95",
		"P99",
	}

	for _, expectedValue := range expectedValues {
		if !strings.Contains(output.String(), expectedValue) {
			t.Errorf(
				"expected output to contain %q, got: %s",
				expectedValue,
				output.String(),
			)
		}
	}
}

func TestHTTPDetailRenderDetailWriteError(t *testing.T) {
	detail := HTTPDetail{}

	writer := &errorWriter{}

	err := detail.RenderDetail(writer)
	if err == nil {
		t.Fatal("expected an error when writing HTTP detail")
	}

	if !strings.Contains(err.Error(), "write HTTP detail") {
		t.Errorf("expected wrapped write error, got: %v", err)
	}
}

type errorWriter struct{}

func (writer *errorWriter) Write([]byte) (int, error) {
	return 0, fmt.Errorf("simulated write failure")
}

func TestHTTPDetailKind(t *testing.T) {
	detail := HTTPDetail{}

	if detail.Kind() != "http" {
		t.Errorf("expected kind http, got %q", detail.Kind())
	}
}

// Compile-time checks for the runner and detail contracts.
var _ runner.TypedRunner[Config] = (*HTTPRunner)(nil)

var _ metrics.Detail = HTTPDetail{}

var _ interface {
	RenderDetail(writer io.Writer) error
} = HTTPDetail{}
