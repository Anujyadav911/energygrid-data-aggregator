package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// DeviceData matches the mock API response format.
type DeviceData struct {
	SerialNumber string  `json:"serial_number"`
	Timestamp    int64   `json:"timestamp"`
	PowerOutput  int     `json:"power_output"`
	Temperature  float64 `json:"temperature,string"`
	Status       string  `json:"status"`
}

type APIClient struct {
	client *http.Client
	config *Config
	logger *slog.Logger
}

func NewAPIClient(config *Config, logger *slog.Logger) *APIClient {
	return &APIClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		config: config,
		logger: logger,
	}
}

func (c *APIClient) FetchBatch(ctx context.Context, snList []string) ([]DeviceData, error) {
	requestBody, err := json.Marshal(map[string][]string{
		"sn_list": snList,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Requirement: Endpoint is fixed for this assignment.
	url := c.config.BaseURL + "/device/real/query"
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
	signature := generateSignature("/device/real/query", c.config.AuthToken, timestamp)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("timestamp", timestamp)
	req.Header.Set("signature", signature)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		c.logger.Warn("API returned non-200", "status", resp.StatusCode, "body", string(bodyBytes))
		
		if resp.StatusCode == http.StatusTooManyRequests {
			return nil, ErrRateLimit
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, ErrAuth
		}
		return nil, fmt.Errorf("%w: status=%d", ErrServer, resp.StatusCode)
	}

	var data []DeviceData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return data, nil
}

func generateSignature(url, token, timestamp string) string {
	data := url + token + timestamp
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
