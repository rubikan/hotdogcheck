package openai

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const apiBaseURL = "https://api.openai.com"

// ConnectivityChecker verifies whether OpenAI API connectivity is available.
type ConnectivityChecker struct {
	apiKey string
	client *http.Client
}

// NewConnectivityChecker builds a new OpenAI connectivity checker.
func NewConnectivityChecker(apiKey string, timeoutSeconds int) *ConnectivityChecker {
	return &ConnectivityChecker{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

// Check performs a lightweight authenticated OpenAI API request.
func (c *ConnectivityChecker) Check(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBaseURL+"/v1/models?limit=1", nil)
	if err != nil {
		return fmt.Errorf("failed to create readiness request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("openai connectivity check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("openai connectivity check returned unexpected status: %d", resp.StatusCode)
	}

	return nil
}
