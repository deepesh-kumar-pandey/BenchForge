# BenchForge

A modular, terminal-first benchmarking tool written in Go, designed to execute workloads, measure performance, and report execution metrics through a unified interface.

BenchForge provides a structured benchmarking engine with typed runners, configurable workloads, reusable presets, and performance reporting. Its architecture is designed to support different benchmark categories without coupling workload execution to the CLI.

## Engineering Highlights

- **Typed runner architecture:** Uses typed runner definitions to keep configuration decoding and workload execution structured.
- **Modular execution engine:** Separates configuration, execution, metrics collection, runner registration, and reporting.
- **Reusable presets:** Provides predefined HTTP workloads for common benchmarking scenarios.
- **Concurrent execution:** Supports configurable concurrency for HTTP workloads.
- **Performance measurement:** Collects request counts, execution duration, throughput, average latency, and percentile latency.
- **Strict configuration:** Uses YAML configuration decoding with validation and rejection of unknown fields.
- **Extensible design:** Keeps runner registration separate from the execution engine to support additional benchmark types.

## Technology Stack

| Technology       | Purpose                        |
| ---------------- | ------------------------------ |
| Go               | Core implementation            |
| YAML             | Benchmark configuration        |
| HTTP             | Network workload execution     |
| Go testing       | Unit and integration testing   |
| Go race detector | Concurrency correctness checks |
| Git and GitHub   | Version control                |

---

## Table of Contents

1. [Overview](#1-overview)
2. [Features](#2-features)
3. [Architecture](#3-architecture)
4. [Execution Flow](#4-execution-flow)
5. [Project Structure](#5-project-structure)
6. [Modules](#6-modules)
7. [CLI Reference](#7-cli-reference)
8. [Benchmark Metrics](#8-benchmark-metrics)
9. [Reliability and Validation](#9-reliability-and-validation)
10. [Testing](#10-testing)
11. [Running Locally](#11-running-locally)
12. [Design Decisions](#12-design-decisions)
13. [Future Improvements](#13-future-improvements)

---

## 1. Overview

<details>
<summary>Expand Overview</summary>

BenchForge is a configurable benchmarking engine built around a modular execution pipeline.

Its purpose is to provide a consistent way to define workloads, execute them through specialized runners, collect measurements, and present the results.

The application currently focuses on HTTP benchmarking.

The engine separates the major responsibilities:

1. Load and decode benchmark configuration.
2. Validate workload definitions.
3. Resolve the appropriate runner.
4. Execute the workload.
5. Collect performance measurements.
6. Calculate aggregate metrics.
7. Generate structured terminal output.

The architecture is intended to make adding new workload types possible without redesigning the existing execution pipeline.

</details>

---

## 2. Features

<details>
<summary>Expand Features</summary>

### Implemented

- Modular Go architecture.
- Typed runner configuration and execution.
- YAML configuration decoding.
- Strict configuration validation.
- HTTP benchmarking.
- Configurable request count.
- Configurable concurrency.
- HTTP request timeout configuration.
- Context-aware cancellation.
- Concurrent worker execution.
- Request success and failure tracking.
- Throughput calculation.
- Average latency measurement.
- P50, P95, and P99 latency reporting.
- Terminal benchmark reporting.
- Reusable benchmark presets.
- Multiple benchmark execution support.
- Preset inspection and execution commands.

### Available HTTP presets

| Preset         | Purpose                          |
| -------------- | -------------------------------- |
| `http-burst`   | Burst-oriented HTTP workload     |
| `http-load`    | Sustained load-oriented workload |
| `http-stress`  | Higher-pressure HTTP workload    |
| `http-latency` | Latency-focused HTTP workload    |

</details>

---

## 3. Architecture

<details>
<summary>Expand Architecture</summary>

BenchForge uses the CLI as its entry point. The CLI loads YAML configuration or resolves presets, invokes the engine with each benchmark definition, and sends the resulting reports to the reporter. The engine delegates workload execution through the executor and runner registry.

The `internal/preset` package keeps built-in definitions in the `builtInPresets` slice as the source of truth and to preserve their listing order. At package initialization, it builds `builtInPresetsByID` (`map[string]Preset`) from that slice for ID-based lookup.

### High-level architecture

```mermaid
flowchart LR
    User([User]) --> Main["cmd/benchforge<br/>main"]
    Main -->|YAML workflow| CLI["internal/cli<br/>CLI.Run"]
    Main -->|preset commands| PresetCLI["internal/cli<br/>PresetCLI"]

    CLI -->|"Load(path)"| Config["internal/config<br/>Load, decode, validate"]
    Config -->|validated benchmarks| CLI
    PresetCLI -->|GetPreset / BuildBenchmarkConfig| Presets["internal/preset<br/>catalog"]
    Presets -->|BenchmarkConfig| PresetCLI

    CLI -->|"Engine.Run(ctx, benchmark)"| Engine["internal/engine<br/>Engine"]
    PresetCLI -->|"Engine.Run(ctx, benchmark)"| Engine
    Engine -->|"Run(ctx, config)"| Executor["internal/executor<br/>Executor"]
    Executor -->|"Get(type)"| Registry["internal/registry<br/>Registry"]
    Registry -->|registered Definition| Executor
    Executor -->|"Decode(config node)"| Definition["internal/runner<br/>Definition"]
    Definition -->|constructs typed task| Task["internal/runner<br/>typedTask"]
    Task -->|"Run(ctx, config)"| HTTP["internal/runner/http<br/>HTTPRunner"]
    HTTP -->|Add measurements; Calculate| Metrics["internal/metrics<br/>Collector"]
    Metrics -->|counts and latency summary| HTTP
    HTTP -->|Outcome| Task
    Task -->|Outcome| Executor
    Executor -->|Outcome| Engine
    Engine -->|Report value| CLI
    CLI -->|"Reporter.Report(results)"| Reporter["internal/reporter<br/>TerminalReporter"]
    PresetCLI -->|"Reporter.Report(result)"| Reporter
    Reporter -->|formatted terminal output| User

    Main -.->|registers HTTP Definition| Registry
    Main -.->|constructs HTTP runner| HTTP
```

### Package dependencies

Arrows show direct Go package imports. The composition root registers and wires the HTTP implementation at startup; the registry itself depends on the runner contract, not on `runner/http`.

```mermaid
flowchart LR
    Main["cmd/benchforge"]
    CLI["internal/cli"]
    Config["internal/config"]
    Preset["internal/preset"]
    Engine["internal/engine"]
    Executor["internal/executor"]
    Registry["internal/registry"]
    Runner["internal/runner<br/>contract"]
    HTTP["internal/runner/http"]
    Metrics["internal/metrics"]
    Reporter["internal/reporter"]

    Main --> CLI
    Main --> Engine
    Main --> Executor
    Main --> Preset
    Main --> Registry
    Main --> Reporter
    Main --> Runner
    Main --> HTTP

    CLI --> Config
    CLI --> Preset
    CLI --> Metrics
    CLI --> Reporter
    Preset --> Config
    Engine --> Config
    Engine --> Executor
    Engine --> Metrics
    Executor --> Config
    Executor --> Metrics
    Executor --> Registry
    Registry --> Runner
    HTTP --> Runner
    HTTP --> Config
    HTTP --> Metrics
    Runner --> Metrics
    Reporter --> Metrics
```

### Architectural principles

- **Separation of concerns:** Each package owns a specific responsibility.
- **Extensibility:** Runner implementations are registered independently.
- **Type safety:** Runner configuration is decoded into typed definitions.
- **Reusability:** Presets provide reusable workload definitions.
- **Testability:** Core components can be tested independently.

### Main components

| Component     | Responsibility                                     |
| ------------- | -------------------------------------------------- |
| CLI           | Handles user commands and application entry points |
| Configuration | Decodes and validates benchmark definitions        |
| Preset        | Manages predefined workloads                       |
| Engine        | Coordinates benchmark execution                    |
| Registry      | Resolves registered runner implementations         |
| Executor      | Executes benchmark workloads                       |
| Runner        | Implements workload-specific execution             |
| Metrics       | Collects and calculates performance measurements   |
| Reporter      | Formats and presents benchmark results             |

</details>

---

## 4. Execution Flow

<details>
<summary>Expand Execution Flow</summary>

### 4.1 Application startup

The application starts through the BenchForge CLI.

The CLI initializes the required components and makes the available benchmark commands accessible.

### 4.2 Configuration and preset resolution

A benchmark can be supplied through configuration or selected from the available presets.

The configuration layer decodes the workload into its corresponding typed definition and validates it before execution.

### 4.3 Runner resolution

The engine uses the runner registry to resolve the implementation associated with the workload type.

This keeps the engine independent of the details of individual benchmark implementations.

### 4.4 Workload execution

The executor coordinates the workload execution.

For HTTP benchmarks, the HTTP runner:

1. Initializes the HTTP client.
2. Creates the configured worker pool.
3. Dispatches benchmark requests.
4. Measures individual request durations.
5. Tracks successful and failed requests.
6. Waits for workers to finish.
7. Calculates the final execution metrics.

### 4.5 Reporting

The metrics collector returns aggregate measurements to the HTTP runner. The resulting outcome travels through the executor and engine to the CLI, which passes the report to the reporter.

The terminal output presents the workload results in a structured format.

### Execution sequence

```mermaid
sequenceDiagram
    actor User
    participant Main as cmd/benchforge main
    participant CLI as internal/cli
    participant Config as internal/config
    participant PresetCLI as internal/cli PresetCLI
    participant Presets as internal/preset
    participant Engine as internal/engine Engine
    participant Executor as internal/executor Executor
    participant Registry as internal/registry Registry
    participant Definition as internal/runner Definition
    participant Task as internal/runner typedTask
    participant HTTP as internal/runner/http HTTPRunner
    participant Metrics as internal/metrics Collector
    participant Reporter as internal/reporter Reporter

    alt YAML-config workflow
        User->>Main: benchforge --config path
        Main->>Registry: Register("http", Definition)
        Main->>CLI: NewCLI(configPath, engine, reporter)
        Main->>CLI: Run(context.Background())
        CLI->>Config: Load(configPath)
        Note over Config: Read YAML, strict-decode, validate
        Config-->>CLI: Config with Benchmarks
        loop Each benchmark
            CLI->>Engine: Run(ctx, BenchmarkConfig)
            Engine->>Executor: Run(ctx, BenchmarkConfig)
            Executor->>Registry: Get(benchmark.Type)
            Registry-->>Executor: Definition
            Executor->>Definition: Decode(&benchmark.Config)
            Definition->>HTTP: Decode runner config and return typed Task
            Definition-->>Executor: typed Task
            Executor->>Task: Run(ctx)
            Task->>HTTP: HTTPRunner.Run(ctx, config)
            HTTP->>Metrics: Add request measurements
            HTTP->>Metrics: Calculate()
            Metrics-->>HTTP: Counts and latency summary
            HTTP-->>Task: Outcome
            Task-->>Executor: Outcome
            Executor-->>Engine: Outcome
            Engine-->>CLI: Report
        end
        CLI->>Reporter: Report(all results)
        Reporter-->>User: Formatted terminal output
    else Preset run workflow
        User->>Main: benchforge preset run preset-ID --target target-URL
        Main->>Registry: Register("http", Definition)
        Main->>PresetCLI: Create PresetCLI(engine, reporter)
        PresetCLI->>Presets: GetPreset(id)
        Presets-->>PresetCLI: Preset definition
        PresetCLI->>Presets: BuildBenchmarkConfig(preset, options)
        Presets-->>PresetCLI: BenchmarkConfig
        PresetCLI->>Engine: Run(ctx, BenchmarkConfig)
        Engine->>Executor: Run(ctx, BenchmarkConfig)
        Executor->>Registry: Get(benchmark.Type)
        Registry-->>Executor: Definition
        Executor->>Definition: Decode(&benchmark.Config)
        Definition->>HTTP: Decode runner config and return typed Task
        Definition-->>Executor: typed Task
        Executor->>Task: Run(ctx)
        Task->>HTTP: HTTPRunner.Run(ctx, config)
        HTTP->>Metrics: Add request measurements
        HTTP->>Metrics: Calculate collector statistics
        Metrics-->>HTTP: Counts and latency summary
        HTTP-->>Task: Outcome
        Task-->>Executor: Outcome
        Executor-->>Engine: Outcome
        Engine-->>PresetCLI: Report
        PresetCLI->>Reporter: Report(single result)
        Reporter-->>User: Formatted terminal output
    end
```

</details>

---

## 5. Project Structure

<details>
<summary>Expand Project Structure</summary>

The project follows a package-oriented structure with a dedicated CLI entry point and internal modules.

```text
.
├── cmd
│   └── benchforge
│       └── main.go
├── internal
│   ├── cli
│   ├── config
│   ├── engine
│   ├── executor
│   ├── metrics
│   ├── preset
│   ├── registry
│   ├── reporter
│   └── runner
│       └── http
├── examples
│   └── benchforge_sample.yaml
├── testdata
│   └── configs
│       ├── benchforge_concurrency.yaml
│       ├── benchforge_default_timeout.yaml
│       ├── benchforge_failure.yaml
│       ├── benchforge_mixed.yaml
│       └── benchforge_timeout.yaml
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

The tree above shows the main architectural packages and the locations of sample and test configurations; individual source and test files are omitted for readability.

</details>

---

## 6. Modules

<details>
<summary>Expand Modules</summary>

### 6.1 `cmd/benchforge`

**Purpose:** Application entry point.

Responsibilities:

- Initialize the CLI.
- Parse command-line arguments.
- Connect the application components.
- Execute the requested command.

### 6.2 `internal/cli`

**Purpose:** Command-line interface.

Responsibilities:

- Handle benchmark commands.
- Parse user input.
- Load benchmark configurations.
- Coordinate preset operations.
- Display execution results.

### 6.3 `internal/config`

**Purpose:** Configuration decoding and validation.

Responsibilities:

- Decode YAML configuration.
- Enforce strict field validation.
- Reject unknown configuration fields.
- Validate decoded workload definitions.

### 6.4 `internal/engine`

**Purpose:** Benchmark orchestration.

Responsibilities:

- Coordinate benchmark execution.
- Resolve the appropriate execution components.
- Manage execution results.
- Return execution outcomes as report values for CLI reporting.

### 6.5 `internal/executor`

**Purpose:** Workload execution coordination.

Responsibilities:

- Execute benchmark workloads.
- Coordinate runner invocation.
- Handle execution outcomes and errors.

### 6.6 `internal/registry`

**Purpose:** Runner registration and resolution.

Responsibilities:

- Register supported runners.
- Resolve runners by workload type.
- Provide a decoupled interface between the engine and runner implementations.

### 6.7 `internal/runner`

**Purpose:** Runner contracts and workload implementations.

The runner layer defines the contracts used by the execution engine.

#### `internal/runner/http`

Implements HTTP workload execution.

```mermaid
flowchart TD
    Run["HTTPRunner.Run(ctx, config)"] --> Validate["Validate config and context"]
    Validate --> Client["Copy configured HTTP client"]
    Client -->|timeout > 0| Override["Apply configured client timeout"]
    Client -->|timeout is zero| Default["Keep default 30s client timeout"]
    Override --> Setup
    Default --> Setup

    subgraph Setup["Execution setup"]
        Collector["metrics.NewCollector()"]
        Jobs["Buffered jobs channel<br/>capacity = concurrency"]
        Workers["Configured worker goroutines"]
    end

    Setup --> Dispatch["Dispatch up to request count"]
    Dispatch -->|job| Jobs
    Dispatch -->|"ctx.Done()"| StopDispatch["Stop dispatching"]
    Jobs --> Workers
    Workers --> NewRequest["NewRequestWithContext(ctx, GET, target)"]
    NewRequest --> ClientDo["HTTP client.Do(request)"]
    ClientDo --> Response["Read and close response body"]
    NewRequest -.->|request creation error| RecordFailure["Record failed measurement"]
    ClientDo -.->|request error or timeout| RecordFailure
    Response -.->|body/close error| RecordFailure
    Response --> Status["Classify status: 200-399 succeeds"]
    Status --> Record["Record latency and outcome"]
    RecordFailure --> Collector
    Record --> Collector
    Dispatch -->|all requests queued| CloseJobs["Close jobs channel"]
    StopDispatch --> CloseJobs
    CloseJobs --> Wait["Wait for all workers"]
    Wait --> CheckContext{"Context cancelled?"}
    CheckContext -->|yes| ReturnError["Return cancellation error"]
    CheckContext -->|no| Calculate["Collector.Calculate()"]
    Calculate --> Aggregate["Counts and mean/P50/P95/P99"]
    Aggregate --> Throughput["Compute requests per second<br/>from total benchmark duration"]
    Throughput --> Outcome["Return metrics.Outcome<br/>duration and HTTPDetail"]
```

Responsibilities:

- Execute HTTP requests.
- Manage concurrent workers.
- Handle request timeouts.
- Support context cancellation.
- Track request outcomes.
- Record request latency.

### 6.8 `internal/preset`

**Purpose:** Reusable benchmark definitions.

Responsibilities:

- Maintain built-in preset definitions.
- Retrieve a preset by ID.
- List available presets in their defined order.
- Build benchmark configurations for preset execution.

### 6.9 `internal/metrics`

**Purpose:** Performance measurement and aggregation.

Responsibilities:

- Collect individual measurements.
- Track successful and failed requests.
- Calculate aggregate counts.
- Calculate latency statistics.
- Calculate throughput.

### 6.10 `internal/reporter`

**Purpose:** Benchmark result presentation.

Responsibilities:

- Format benchmark outcomes.
- Display execution statistics.
- Present latency and throughput measurements.

</details>

---

## 7. CLI Reference

<details>
<summary>Expand CLI Reference</summary>

BenchForge provides commands for interacting with benchmark presets.

### List presets

```bash
./benchforge preset list
```

Displays the available benchmark presets.

### Show preset details

```bash
./benchforge preset show http-burst
```

Displays the configuration and details of a selected preset.

### Run a preset

```bash
./benchforge preset run http-burst --target http://localhost:8080
```

Executes the selected HTTP preset against the specified target.

### Build the executable

```bash
go build -o benchforge ./cmd/benchforge
```

### Display command help

```bash
./benchforge --help
```

</details>

---

## 8. Benchmark Metrics

<details>
<summary>Expand Benchmark Metrics</summary>

BenchForge collects measurements during workload execution and calculates aggregate performance statistics.

### Request statistics

| Metric   | Description                     |
| -------- | ------------------------------- |
| Requests | Total requests executed         |
| Success  | Successfully completed requests |
| Failures | Failed requests                 |

### Performance statistics

| Metric          | Description                    |
| --------------- | ------------------------------ |
| Duration        | Total benchmark execution time |
| Throughput      | Requests completed per second  |
| Average latency | Mean request duration          |
| P50             | 50th percentile latency        |
| P95             | 95th percentile latency        |
| P99             | 99th percentile latency        |

### Terminal output

The terminal reporter presents benchmark results using columns such as:

```text
Requests  Success  Fail  Duration  Throughput  Avg  P50  P95  P99
```

Latency percentiles help identify response-time distribution and tail-latency behavior that an average alone cannot reveal.

</details>

---

## 9. Reliability and Validation

<details>
<summary>Expand Reliability and Validation</summary>

### 9.1 Strict configuration decoding

Configuration decoding rejects unknown fields instead of silently accepting potentially incorrect configuration.

### 9.2 Configuration validation

Workload definitions are validated before execution to prevent invalid benchmark settings from reaching the runner.

### 9.3 Context cancellation

The execution pipeline supports context cancellation.

HTTP requests use the benchmark context, allowing cancellation to propagate to in-flight operations.

### 9.4 Request timeouts

HTTP workloads support configurable request timeouts, with a default timeout when no custom value is provided.

### 9.5 Concurrent execution

The HTTP runner uses a worker pool to execute requests concurrently.

A synchronization mechanism ensures workers complete before benchmark results are calculated.

### 9.6 Error handling

The runner records individual request failures and continues processing other requests where possible.

Execution-level errors are returned to the calling engine.

</details>

---

## 10. Testing

<details>
<summary>Expand Testing</summary>

BenchForge uses Go's testing framework to validate individual modules and their interactions.

### Run all tests

```bash
go test -v ./...
```

### Run tests with the race detector

```bash
go test -race -v ./...
```

### Run tests for a specific package

```bash
go test -v ./internal/runner/http
```

### Generate coverage report

```bash
go test -coverprofile=coverage.out ./...
```

### Inspect coverage by function

```bash
go tool cover -func=coverage.out
```

Testing focuses on:

- Configuration decoding and validation.
- Runner registration and resolution.
- Workload execution.
- HTTP response handling.
- Context cancellation.
- Concurrent execution.
- Metrics calculation.
- CLI behavior.
- Error handling.

</details>

---

## 11. Running Locally

<details>
<summary>Expand Running Locally</summary>

### Prerequisites

- Go installed.
- Git installed.
- Linux, macOS, or Windows development environment.

### Clone the repository

```bash
git clone https://github.com/deepesh-kumar-pandey/benchforge.git
cd benchforge
```

### Download dependencies

```bash
go mod download
```

### Build BenchForge

```bash
go build -o benchforge ./cmd/benchforge
```

### Run BenchForge

```bash
./benchforge --help
```

### Run an HTTP benchmark

Start a local HTTP server or provide another reachable HTTP endpoint.

```bash
./benchforge preset list
./benchforge preset show http-burst
./benchforge preset run http-burst --target http://localhost:8080
```

### Rebuild after source changes

```bash
go build -o benchforge ./cmd/benchforge
```

The executable is generated in the project root.

</details>

---

## 12. Design Decisions

<details>
<summary>Expand Design Decisions</summary>

### 12.1 Modular package boundaries

The CLI, engine, executor, registry, runners, metrics, and reporter are kept separate to reduce coupling.

### 12.2 Typed runner architecture

Typed runner definitions allow workload configuration to be decoded into the appropriate structure instead of relying on loosely typed configuration throughout the execution pipeline.

### 12.3 Runner registry

The registry separates runner discovery from benchmark orchestration.

The engine does not need to know the internal implementation details of every workload type.

### 12.4 Preset-based workloads

Presets make common benchmark scenarios reusable and easier to execute without repeatedly defining the same workload parameters.

### 12.5 Measurement-driven reporting

BenchForge reports multiple latency percentiles rather than relying exclusively on average response time.

This makes performance analysis more informative, particularly when workloads have uneven response-time distributions.

### 12.6 Testing before expansion

New capabilities should preserve the existing execution contracts and be validated through tests before being integrated into the main execution pipeline.

### 12.7 Built-in Preset Lookup

The built-in preset slice remains the source of truth, and package initialization builds the ID lookup map from it. `GetPreset()` uses the map instead of iterating over the slice; `GetPresets()` continues to return presets in slice order. Adding a preset to the slice includes it in the lookup map during initialization. User-defined YAML benchmark configurations remain separate from the built-in preset catalog.

#### Before — Linear Search (previous implementation)

The previous implementation iterates through the slice until it finds a matching preset ID. This code is shown for historical comparison only and is no longer used by BenchForge.

```go
func GetPreset(id string) (Preset, error) {
    for _, preset := range builtInPresets {
        if preset.ID == id {
            return preset, nil
        }
    }

    return Preset{}, fmt.Errorf("preset %q not found", id)
}
```

#### After — Hash Map Lookup (current implementation)

The current implementation uses the preset ID as a map key to retrieve the corresponding preset directly.

```go
func GetPreset(id string) (Preset, error) {
    preset, exists := builtInPresetsByID[id]
    if !exists {
        return Preset{}, fmt.Errorf("preset %q not found", id)
    }

    return preset, nil
}
```

| Operation                       | Data Structure | Time Complexity |
| ------------------------------- | -------------- | --------------- |
| List all presets                | Slice          | O(n)            |
| Retrieve preset by ID (before)  | Slice          | O(n)            |
| Retrieve preset by ID (after)   | Hash map       | O(1) average    |

Hash-map lookup is O(1) on average; this is not a guaranteed worst-case bound.

</details>

---

## 13. Future Improvements

<details>
<summary>Expand Future Improvements</summary>

The following items represent planned extensions, not currently implemented functionality.

### Additional benchmark runners

- Network benchmarking.
- Go benchmark execution.
- C and C++ benchmark execution.
- End-to-end workload benchmarking.
- Custom benchmark integrations.

### Reporting

- JSON output.
- CSV export.
- Historical benchmark results.
- Performance regression detection.

### Performance analysis

- CPU utilization measurements.
- Memory utilization measurements.
- Extended workload profiling.

### User interface

- Terminal-based interactive dashboard.
- Live workload execution statistics.
- Historical performance visualization.

### Extensibility

- Custom runner registration.
- Additional workload definitions.
- More configurable benchmark execution strategies.

</details>

---

## License

BenchForge is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Deepesh Kumar Pandey.

See the [LICENSE](LICENSE) file for the full license text.

