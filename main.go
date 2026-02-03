package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Graceful shutdown on SIGINT/SIGTERM.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := LoadConfig()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("Starting EnergyGrid Client", "config", cfg)

	client := NewAPIClient(cfg, logger)
	limiter := NewRateLimiter(cfg.RateLimitInterval)
	aggregator := NewAggregator(client, limiter, logger)

	// Generate dummy serial numbers.
	serialNumbers := generateSerialNumbers(500)

	startTime := time.Now()
	results, err := aggregator.Run(ctx, serialNumbers)
	duration := time.Since(startTime)

	if err != nil {
		if errors.Is(err, context.Canceled) {
			logger.Warn("Aggregation cancelled by user")
		} else {
			logger.Error("Aggregation failed", "error", err)
			os.Exit(1)
		}
	}

	logger.Info("Aggregation Complete", 
		"duration_ms", duration.Milliseconds(),
		"fetched", len(results),
		"total", len(serialNumbers),
	)

	saveReport(results, duration, cfg)
}

func generateSerialNumbers(count int) []string {
	sns := make([]string, count)
	for i := 0; i < count; i++ {
		sns[i] = fmt.Sprintf("SN-%03d", i)
	}
	return sns
}

type Report struct {
	Metadata ReportMetadata        `json:"metadata"`
	Data     map[string]DeviceData `json:"data"`
}

type ReportMetadata struct {
	Timestamp     time.Time     `json:"timestamp"`
	DurationMS    int64         `json:"duration_ms"`
	TotalDevices  int           `json:"total_devices"`
	Config        *Config       `json:"config"`
}

func saveReport(data map[string]DeviceData, duration time.Duration, cfg *Config) {
	report := Report{
		Metadata: ReportMetadata{
			Timestamp:    time.Now(),
			DurationMS:   duration.Milliseconds(),
			TotalDevices: len(data),
			Config:       cfg,
		},
		Data: data,
	}

	file, _ := json.MarshalIndent(report, "", "  ")
	_ = os.WriteFile("report.json", file, 0644)
}
