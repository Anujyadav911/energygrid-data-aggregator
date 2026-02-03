package main

import (
	"context"
	"errors"
	"log/slog"
)

type Aggregator struct {
	client  *APIClient
	limiter *RateLimiter
	logger  *slog.Logger
}

func NewAggregator(client *APIClient, limiter *RateLimiter, logger *slog.Logger) *Aggregator {
	return &Aggregator{
		client:  client,
		limiter: limiter,
		logger:  logger,
	}
}

func (a *Aggregator) Run(ctx context.Context, serialNumbers []string) (map[string]DeviceData, error) {
	results := make(map[string]DeviceData)
	batches := chunkSlice(serialNumbers, 10)
	totalBatches := len(batches)

	a.logger.Info("Starting data aggregation", "total_devices", len(serialNumbers), "batches", totalBatches)

	for i, batch := range batches {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		data, err := a.fetchWithRetry(ctx, batch, 3)
		if err != nil {
			a.logger.Error("Failed to fetch batch", "batch_index", i, "error", err)
			continue
		}

		for _, item := range data {
			results[item.SerialNumber] = item
		}
		
		a.logger.Info("Batch completed", "batch", i+1, "total", totalBatches, "devices", len(data))
	}

	return results, nil
}

func (a *Aggregator) fetchWithRetry(ctx context.Context, batch []string, maxRetries int) ([]DeviceData, error) {
	var err error
	for attempt := 0; attempt < maxRetries; attempt++ {
		// Rate limit check before every attempt, including retries.
		if waitErr := a.limiter.Wait(ctx); waitErr != nil {
			return nil, waitErr
		}

		data, fetchErr := a.client.FetchBatch(ctx, batch)
		if fetchErr == nil {
			return data, nil
		}

		if errors.Is(fetchErr, ErrRateLimit) {
			a.logger.Warn("Rate limit hit", "attempt", attempt+1)
			continue
		}
		
		// Network or server error - retry with standard rate limiting.
		a.logger.Warn("Request failed", "error", fetchErr, "attempt", attempt+1)
		err = fetchErr
	}
	return nil, err
}

func chunkSlice(slice []string, chunkSize int) [][]string {
	var chunks [][]string
	for i := 0; i < len(slice); i += chunkSize {
		end := i + chunkSize
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}
