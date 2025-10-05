package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// APIClient represents a client for interacting with the LLM API
type APIClient struct {
	client *resty.Client
}

// NewAPIClient creates a new API client
func NewAPIClient() *APIClient {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	return &APIClient{client: client}
}

// LoadModels fetches all available models from the API
func (c *APIClient) LoadModels(baseURL, apiKey string) ([]string, error) {
	var modelsResp ModelsResponse

	resp, err := c.client.R().
		SetHeader("Authorization", "Bearer "+apiKey).
		SetResult(&modelsResp).
		Get(baseURL + "/models")

	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}

	if resp.IsError() {
		return nil, errors.New(resp.String())
	}

	modelList := make([]string, 0, len(modelsResp.Data))
	for _, modelInfo := range modelsResp.Data {
		modelList = append(modelList, modelInfo.ID)
	}

	return modelList, nil
}

// TestModel tests a specific model with the given prompt
func (c *APIClient) TestModel(baseURL, apiKey, model, prompt string) (*TestResult, error) {
	start := time.Now()

	// Create the request
	req := ChatCompletionRequest{
		Model: model,
		Messages: []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}

	// Marshal the request body
	body, err := json.Marshal(req)
	if err != nil {
		return &TestResult{
			Model:      model,
			Status:     "Error",
			Latency:    time.Since(start),
			Response:   "",
			LastUpdate: time.Now(),
			Error:      fmt.Sprintf("JSON marshaling error: %v", err),
		}, nil
	}

	// Set a longer timeout for model testing
	c.client.SetTimeout(60 * time.Second)

	// Make the request
	url := baseURL + "/chat/completions"
	resp, err := c.client.R().
		SetHeader("Authorization", "Bearer "+apiKey).
		SetHeader("Content-Type", "application/json").
		SetBody(body).
		Post(url)

	latency := time.Since(start)

	// Reset timeout to default
	c.client.SetTimeout(10 * time.Second)

	if err != nil {
		return &TestResult{
			Model:      model,
			Status:     "Error",
			Latency:    latency,
			Response:   "",
			LastUpdate: time.Now(),
			Error:      fmt.Sprintf("Request error: %v", err),
		}, nil
	}

	// Check if the response status code is not 2xx
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return &TestResult{
			Model:      model,
			Status:     fmt.Sprintf("Error: %d", resp.StatusCode()),
			Latency:    latency,
			Response:   resp.String(),
			LastUpdate: time.Now(),
			Error:      fmt.Sprintf("HTTP error: %d - %s", resp.StatusCode(), resp.Body()),
		}, nil
	}

	// Parse the response
	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(resp.Body(), &chatResp); err != nil {
		return &TestResult{
			Model:      model,
			Status:     "Error",
			Latency:    latency,
			Response:   "",
			LastUpdate: time.Now(),
			Error:      fmt.Sprintf("JSON unmarshal error: %v", err),
		}, nil
	}

	// Extract the response text
	responseText := ""
	if len(chatResp.Choices) > 0 && chatResp.Choices[0].Message.Content != "" {
		responseText = chatResp.Choices[0].Message.Content
	} else {
		responseText = "[No response content]"
	}

	return &TestResult{
		Model:      model,
		Status:     "Success",
		Latency:    latency,
		Response:   responseText,
		LastUpdate: time.Now(),
		Error:      "",
	}, nil
}
