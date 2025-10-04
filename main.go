package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/go-resty/resty/v2"
)

const defaultPrompt = "Hello, please provide a brief introduction of yourself."
const defaultConcurrency = 3

type ModelInfo struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
	Object  string `json:"object"`
}

type ModelsResponse struct {
	Data []ModelInfo `json:"data"`
}

type ChatCompletionRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Stream bool `json:"stream"`
}

type ChatCompletionChoice struct {
	Index        int    `json:"index"`
	FinishReason string `json:"finish_reason"`
	Message      struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
}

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

type TestResult struct {
	Model      string
	Status     string // "Testing", "Success", "Error", "Timeout"
	Latency    time.Duration
	Response   string
	LastUpdate time.Time
	Error      string
	mu         sync.RWMutex
}

type model struct {
	baseURL        string
	apiKey         string
	prompt         string
	selectedModels []string
	results        map[string]*TestResult
	models         []string
	modelStates    map[string]bool // true if currently being tested
	concurrency    int
	modelChan      chan string
	done           chan struct{}
	program        *tea.Program
	width          int
	height         int
	scrollOffset   int
}

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Background(lipgloss.Color("#6200ea")).
			Padding(0, 1).
			MarginBottom(1)

	tableHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ffffff")).
				Background(lipgloss.Color("#37474f")).
				Padding(0, 1)

	tableCellStyle = lipgloss.NewStyle().
			Padding(0, 1)

	statusSuccessStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#4caf50"))

	statusErrorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#f44336"))

	statusTestingStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#ff9800"))
)

func newModel(baseURL, apiKey, prompt string, selectedModels []string, concurrency int) *model {
	return &model{
		baseURL:        baseURL,
		apiKey:         apiKey,
		prompt:         prompt,
		selectedModels: selectedModels,
		results:        make(map[string]*TestResult),
		models:         []string{},
		modelStates:    make(map[string]bool),
		concurrency:    concurrency,
		modelChan:      make(chan string, 100),
		done:           make(chan struct{}),
	}
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(
		m.startTesting(),
		tea.EnterAltScreen,
	)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
		case "down", "j":
			visibleRows := m.height - 6 // account for header and title
			if m.scrollOffset < len(m.selectedModels)-visibleRows {
				m.scrollOffset++
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case resultMsg:
		model := msg.model
		result := msg.result
		if existing, ok := m.results[model]; ok {
			existing.mu.Lock()
			existing.Status = result.Status
			existing.Latency = result.Latency
			existing.Response = result.Response
			existing.LastUpdate = result.LastUpdate
			existing.Error = result.Error
			existing.mu.Unlock()
		} else {
			m.results[model] = result
		}
		m.modelStates[model] = false // finished testing

		// Check if all models are done and start next test if so
		m.checkAllDone()
	}

	return m, nil
}

func (m *model) View() string {
	if len(m.results) == 0 {
		return titleStyle.Render("LLM API Testing Tool") + "\n\nNo models to test yet..."
	}

	var s strings.Builder
	s.WriteString(titleStyle.Render("LLM API Testing Tool") + "\n")

	// Create headers
	modelColWidth := max(15, m.width/4) - 2
	statusColWidth := max(10, m.width/8) - 2
	latencyColWidth := max(12, m.width/6) - 2
	responseColWidth := m.width - modelColWidth - statusColWidth - latencyColWidth - 6 - 8 // account for borders and spacing

	headers := tableHeaderStyle.Render(fmt.Sprintf("%-*s │ %-*s │ %-*s │ %s",
		modelColWidth, "MODEL",
		statusColWidth, "STATUS",
		latencyColWidth, "LATENCY",
		"RESPONSE",
	))
	s.WriteString(headers + "\n")

	// Sort selected models alphabetically
	sortedModels := make([]string, len(m.selectedModels))
	copy(sortedModels, m.selectedModels)
	sort.Strings(sortedModels)

	// Calculate visible range
	start := m.scrollOffset
	visibleRows := m.height - 6
	end := start + visibleRows - 1 // -1 to account for header
	if end > len(sortedModels)-1 {
		end = len(sortedModels) - 1
	}

	// Render table rows
	for i := start; i <= end && i < len(sortedModels); i++ {
		modelName := sortedModels[i]
		result := m.results[modelName]

		status := "Waiting"
		statusStyle := tableCellStyle
		if result != nil {
			result.mu.RLock()
			status = result.Status
			if strings.Contains(status, "Success") {
				statusStyle = tableCellStyle.Copy().Foreground(lipgloss.Color("#4caf50"))
			} else if strings.Contains(status, "Error") || strings.Contains(status, "Timeout") {
				statusStyle = tableCellStyle.Copy().Foreground(lipgloss.Color("#f44336"))
			} else if status == "Testing" {
				statusStyle = tableCellStyle.Copy().Foreground(lipgloss.Color("#ff9800"))
			}
			result.mu.RUnlock()
		}

		latency := "- ms"
		resp := ""
		if result != nil {
			result.mu.RLock()
			latency = fmt.Sprintf("%.2f ms", float64(result.Latency)/float64(time.Millisecond))
			resp = truncateString(result.Response, responseColWidth-3)
			result.mu.RUnlock()
		}

		row := fmt.Sprintf("%-*s │ %-*s │ %-*s │ %s",
			modelColWidth, truncateString(modelName, modelColWidth),
			statusColWidth, status,
			latencyColWidth, latency,
			resp,
		)
		s.WriteString(statusStyle.Render(row) + "\n")
	}

	s.WriteString(fmt.Sprintf("\nUse ↑/↓ to scroll, q to quit. Testing %d models (%d concurrent)",
		len(sortedModels), m.concurrency))

	return s.String()
}

func loadModels(baseURL, apiKey string) ([]string, error) {
	client := resty.New()
	client.SetTimeout(10 * time.Second)

	var modelsResp ModelsResponse

	resp, err := client.R().
		SetHeader("Authorization", "Bearer "+apiKey).
		SetResult(&modelsResp).
		Get(baseURL + "/models")

	if err != nil {
		return nil, err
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

func (m *model) startTesting() tea.Cmd {
	return func() tea.Msg {
		// Initialize results for all selected models
		for _, model := range m.selectedModels {
			m.results[model] = &TestResult{
				Model:      model,
				Status:     "Waiting",
				Latency:    0,
				Response:   "",
				LastUpdate: time.Now(),
			}
		}

		// Start testing workers
		for i := 0; i < m.concurrency; i++ {
			go m.testWorker()
		}

		// Queue selected models for testing
		go func() {
			for _, model := range m.selectedModels {
				m.modelChan <- model
			}
		}()

		return nil
	}
}

func (m *model) testWorker() {
	client := resty.New()
	client.SetTimeout(60 * time.Second) // Allow for longer-running models

	for model := range m.modelChan {
		m.modelStates[model] = true // mark as testing

		start := time.Now()
		req := ChatCompletionRequest{
			Model: model,
			Messages: []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			}{
				{
					Role:    "user",
					Content: m.prompt,
				},
			},
			Stream: false,
		}

		body, err := json.Marshal(req)
		if err != nil {
			result := &TestResult{
				Model:      model,
				Status:     "Error",
				Latency:    time.Since(start),
				Response:   "",
				LastUpdate: time.Now(),
				Error:      fmt.Sprintf("JSON marshaling error: %v", err),
			}
			m.program.Send(resultMsg{model: model, result: result})
			continue
		}

		url := m.baseURL + "/chat/completions"
		resp, err := client.R().
			SetHeader("Authorization", "Bearer "+m.apiKey).
			SetHeader("Content-Type", "application/json").
			SetBody(body).
			Post(url)
		latency := time.Since(start)

		if err != nil {
			result := &TestResult{
				Model:      model,
				Status:     "Error",
				Latency:    latency,
				Response:   "",
				LastUpdate: time.Now(),
				Error:      fmt.Sprintf("Request error: %v", err),
			}
			m.program.Send(resultMsg{model: model, result: result})
			continue
		}

		// Check if the response status code is not 2xx
		if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
			result := &TestResult{
				Model:      model,
				Status:     fmt.Sprintf("Error: %d", resp.StatusCode()),
				Latency:    latency,
				Response:   strings.ReplaceAll(resp.String(), "\n", ""),
				LastUpdate: time.Now(),
				Error:      fmt.Sprintf("HTTP error: %d - %s", resp.StatusCode(), resp.Body()),
			}
			m.program.Send(resultMsg{model: model, result: result})
			continue
		}

		var chatResp ChatCompletionResponse
		if err := json.Unmarshal(resp.Body(), &chatResp); err != nil {
			result := &TestResult{
				Model:      model,
				Status:     "Error",
				Latency:    latency,
				Response:   "",
				LastUpdate: time.Now(),
				Error:      fmt.Sprintf("JSON unmarshal error: %v", err),
			}
			m.program.Send(resultMsg{model: model, result: result})
			continue
		}

		responseText := ""
		if len(chatResp.Choices) > 0 && chatResp.Choices[0].Message.Content != "" {
			responseText = chatResp.Choices[0].Message.Content
		} else {
			responseText = "[No response content]"
		}

		result := &TestResult{
			Model:      model,
			Status:     "Success",
			Latency:    latency,
			Response:   strings.ReplaceAll(responseText, "\n", ""),
			LastUpdate: time.Now(),
			Error:      "",
		}

		m.program.Send(resultMsg{model: model, result: result})
	}
}

func (m *model) checkAllDone() {
	if len(m.results) != len(m.selectedModels) {
		return
	}

	done := true
	for _, model := range m.selectedModels {
		if m.modelStates[model] {
			done = false
			break
		}
	}

	if done {
		// Add one more event to queue to indicate completion
		select {
		case <-m.done:
			// already notified or shutting down
		default:
			close(m.done)
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return strings.Repeat(".", maxLen)
	}
	return s[:maxLen-3] + "..."
}

type resultMsg struct {
	model  string
	result *TestResult
}

func main() {
	// 定义命令行参数
	var (
		baseURL     = flag.String("url", "", "API Base URL (required)")
		apiKey      = flag.String("key", "", "API Key (required)")
		prompt      = flag.String("prompt", defaultPrompt, "Test prompt")
		concurrency = flag.Int("concurrency", defaultConcurrency, "Number of concurrent tests")
		interactive = flag.Bool("interactive", false, "Use interactive mode")
	)
	flag.Parse()

	// 如果 URL 或 Key 为空，或者明确指定了交互模式，则使用交互式输入
	if *baseURL == "" || *apiKey == "" || *interactive {
		var baseURLStr, apiKeyStr, promptStr string

		baseURLStr = *baseURL
		apiKeyStr = *apiKey
		promptStr = *prompt

		// 使用 huh 进行交互式输入
		err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("API Base URL").
					Description("Enter the base URL for the OpenAI-compatible API").
					Placeholder("https://xxx/v1").
					Value(&baseURLStr).
					Validate(func(str string) error {
						if str == "" {
							return fmt.Errorf("base URL cannot be empty")
						}
						return nil
					}),
			),
			huh.NewGroup(
				huh.NewInput().
					Title("API Key").
					Description("Enter your API authentication key").
					Placeholder("sk-...").
					Value(&apiKeyStr).
					Validate(func(str string) error {
						if str == "" {
							return fmt.Errorf("API key cannot be empty")
						}
						return nil
					}),
			),
			huh.NewGroup(
				huh.NewInput().
					Title("Test Prompt").
					Description("Prompt to test the models with").
					Placeholder(defaultPrompt).
					Value(&promptStr),
			),
		).Run()

		if err != nil || baseURLStr == "" || apiKeyStr == "" {
			if err != nil {
				fmt.Printf("Form error: %v\n", err)
			}
			os.Exit(1)
		}

		// 更新变量
		*baseURL = baseURLStr
		*apiKey = apiKeyStr
		*prompt = promptStr
	}

	// 验证必填参数
	if *baseURL == "" || *apiKey == "" {
		fmt.Println("Error: Both --url and --key are required")
		fmt.Println("Usage: llm-tester --url <API_URL> --key <API_KEY> [options]")
		fmt.Println("Or use --interactive for interactive mode")
		os.Exit(1)
	}

	fmt.Println("Fetching available models...")

	// Trim trailing slash
	*baseURL = strings.TrimSuffix(strings.TrimSpace(*baseURL), "/")

	// Fetch all models from the API
	models, err := loadModels(*baseURL, *apiKey)
	if err != nil {
		fmt.Printf("Error loading models: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d models.\n", len(models))

	if len(models) == 0 {
		fmt.Println("No models found in the API. Exiting.")
		os.Exit(0)
	}

	// Allow the user to select models to test using huh multi-select
	var selectedModels []string
	modelOptions := make([]huh.Option[string], len(models))
	for i, model := range models {
		modelOptions[i] = huh.NewOption(model, model)
	}

	modelSelectorForm := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Choose Models to Test").
				Description("Select one or more models to test").
				Options(modelOptions...).
				Value(&selectedModels),
		),
	)

	err = modelSelectorForm.Run()
	if err != nil {
		fmt.Printf("Model selection error: %v\n", err)
		os.Exit(1)
	}

	if len(selectedModels) == 0 {
		selectedModels = models
	}

	fmt.Printf("\nSelected %d models for testing.\n", len(selectedModels))
	fmt.Printf("Starting UI... Press 'q' to quit\n")

	model := newModel(*baseURL, *apiKey, *prompt, selectedModels, *concurrency)
	program := tea.NewProgram(model, tea.WithAltScreen())
	model.program = program

	_, err = program.Run()
	if err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
