# EnergyGrid Data Aggregator

<div align="center">
  <img src="assets/proof-1.png" width="800" />
  <img src="assets/proof-2.png" width="800" />
  <img src="assets/proof-3.png" width="800" />
</div>

A production-grade Go client application that fetches real-time telemetry data from 500 solar inverters via an EnergyGrid API. It strictly adheres to rate limits and demonstrates robust backend engineering practices including structural logging, configuration management, and graceful shutdown.

## Features

-   **Strict Rate Limiting**: Guarantees a minimum 1.2s gap between requests using monotonic time tracking to eliminate HTTP 429 errors.
-   **Resilience**: Automated retries for transient failures, sharing the same strict rate limiter gate.
-   **Security**: MD5-based request signing (`URL + Token + Timestamp`).
-   **Observability**: Structured JSON logging (`log/slog`) for production-grade monitoring.
-   **Configurability**: Environment-variable driven configuration.
-   **Graceful Shutdown**: Handles OS signals (SIGINT/SIGTERM) to exit cleanly.

## Project Structure

-   `main.go`: Application entry point, wiring, and lifecycle management.
-   `config.go`: Configuration loading from environment variables.
-   `api.go`: HTTP client with request signing and error classification.
-   `limiter.go`: Strict blocking rate limiter using monotonic time.
-   `aggregator.go`: Orchestrates batching, retries, and data collection.
-   `errors.go`: Typed sentinel errors for consistent handling.
-   `mock-api/`: Node.js mock server simulating strict rate constraints.

## Configuration

The application uses safe defaults but can be overridden via environment variables:

| Variable | Default | Description |
| :--- | :--- | :--- |
| `API_BASE_URL` | `http://localhost:3000` | Base URL of the EnergyGrid API |
| `API_AUTH_TOKEN` | `interview_token_123` | Authentication token |
| `RATE_LIMIT_INTERVAL_MS` | `1200` | Minimum gap between requests in ms |
| `BATCH_SIZE` | `10` | Number of devices per request |
| `MAX_RETRIES` | `3` | Maximum retry attempts per batch |

## Setup & Running

### 1. Start the Mock API
```bash
cd mock-api
npm install
npm start
```

### 2. Run the Client
```bash
#in different terminal from project root
# Run with defaults
go run .

# Run with custom config
RateLimitInterval=2000 go run .
```

## Output

### Structured Logs
The application outputs machine-readable JSON logs:
```json
{"time":"2026-02-03T23:00:00Z","level":"INFO","msg":"Starting EnergyGrid Client","config":{...}}
{"time":"2026-02-03T23:00:01Z","level":"INFO","msg":"Batch completed","batch":1,"total":50,"devices":10}
```

### Report Artifact
A final report is saved to `report.json` containing:
-   **Metadata**: Execution duration, timestamp, and active configuration.
-   **Data**: Aggregated telemetry for all devices.

## Logic Deep Dive

### Strict Rate Limiting
Instead of a simple ticker, `limiter.go` uses monotonic time tracking. Before every request (initial or retry), it calculates the elapsed time since the last successful request gate pass. If the interval (1.2s) hasn't passed, it sleeps for the precise difference. This guarantees mathematically strict spacing regardless of network jitter or retry anomalies.

### Error Handling
Errors are typed (`ErrRateLimit`, `ErrAuth`, `ErrServer`) allowing the aggregator to make intelligent decisions—retrying transient issues while respecting the global rate limit, and failing fast on fatal configuration errors.
