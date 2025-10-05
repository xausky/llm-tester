package internal

import (
	"sync"
	"time"
)

// ModelInfo represents information about an LLM model from the API
type ModelInfo struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
	Object  string `json:"object"`
}

// ModelsResponse represents the response from the models API endpoint
type ModelsResponse struct {
	Data []ModelInfo `json:"data"`
}

// ChatCompletionRequest represents a request to the chat completion API
type ChatCompletionRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Stream bool `json:"stream"`
}

// ChatCompletionChoice represents a choice in the chat completion response
type ChatCompletionChoice struct {
	Index        int    `json:"index"`
	FinishReason string `json:"finish_reason"`
	Message      struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
}

// ChatCompletionResponse represents the response from the chat completion API
type ChatCompletionResponse struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
	Usage   struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// TestResult holds the outcome of a single model test
type TestResult struct {
	Model      string
	Status     string // "Testing", "Success", "Error", "Timeout"
	Latency    time.Duration
	Response   string
	LastUpdate time.Time
	Error      string
	mu         sync.RWMutex
}

// ResultMsg is the message type used by the bubbletea loop to update results
type ResultMsg struct {
	Model  string
	Result *TestResult
}

// AppModel represents the application state and logic
type AppModel struct {
	BaseURL        string
	APIKey         string
	Prompt         string
	SelectedModels []string
	Results        map[string]*TestResult
	ModelStates    map[string]bool
	Concurrency    int
	ModelChan      chan string
	Done           chan struct{}
	Width, Height  int
	ScrollOffset   int
}
