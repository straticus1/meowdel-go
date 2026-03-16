// Package meowdel provides an official Go client for the Meowdel AI API.
package meowdel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	defaultBaseURL = "https://meowdel.ai"
	defaultTimeout = 30 * time.Second
	version        = "0.1.0"
)

// Client is the Meowdel API client
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// Config holds client configuration
type Config struct {
	APIKey  string
	BaseURL string
	Timeout time.Duration
}

// NewClient creates a new Meowdel API client
func NewClient(config *Config) (*Client, error) {
	if config == nil {
		config = &Config{}
	}

	// Get API key from config or environment
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("MEOWDEL_API_KEY")
	}
	if apiKey == "" {
		return nil, &AuthenticationError{Message: "API key required. Set MEOWDEL_API_KEY env var or pass in config"}
	}

	// Set defaults
	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv("MEOWDEL_API_URL")
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}

	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// doRequest performs an HTTP request with authentication and error handling
func (c *Client) doRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	url := fmt.Sprintf("%s/api/v1%s", c.baseURL, endpoint)

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "meowdel-go/"+version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &NetworkError{Message: err.Error()}
	}

	// Handle HTTP errors
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()

		var errorResp struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err != nil {
			return nil, &APIError{
				StatusCode: resp.StatusCode,
				Message:    fmt.Sprintf("HTTP %d", resp.StatusCode),
			}
		}

		switch resp.StatusCode {
		case 401:
			return nil, &AuthenticationError{Message: errorResp.Error}
		case 429:
			return nil, &RateLimitError{Message: "Rate limit exceeded"}
		default:
			return nil, &APIError{
				StatusCode: resp.StatusCode,
				Message:    errorResp.Error,
			}
		}
	}

	return resp, nil
}

// Chat sends a chat message to Meowdel
func (c *Client) Chat(req *ChatRequest) (*ChatResponse, error) {
	if req.Message == "" {
		return nil, &ValidationError{Message: "message is required"}
	}

	if req.Personality == "" {
		req.Personality = "mittens"
	}

	resp, err := c.doRequest("POST", "/chat", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &chatResp, nil
}

// Combine sends a combine operations request
func (c *Client) Combine(req *CombineRequest) (*CombineResponse, error) {
	if req.Query == "" {
		return nil, &ValidationError{Message: "query is required"}
	}
	if len(req.Operations) == 0 {
		return nil, &ValidationError{Message: "operations are required"}
	}

	if req.PrimaryPersonality == "" {
		req.PrimaryPersonality = "mittens"
	}
	if req.SecondaryPersonality == "" {
		req.SecondaryPersonality = "professor"
	}

	resp, err := c.doRequest("POST", "/combine", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var combineResp CombineResponse
	if err := json.NewDecoder(resp.Body).Decode(&combineResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &combineResp, nil
}

// HealthCheck checks API health
func (c *Client) HealthCheck() (*HealthResponse, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/api/health", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var health HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		return nil, err
	}

	return &health, nil
}
