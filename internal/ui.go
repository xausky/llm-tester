package internal

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// StartTestingMsg is a message to start the testing process
type StartTestingMsg struct{}

// RefreshMsg is a message to refresh the UI
type RefreshMsg struct{}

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

// NewAppModel creates a new application model
func NewAppModel(baseURL, apiKey, prompt string, selectedModels []string, concurrency int) *AppModel {
	return &AppModel{
		BaseURL:        baseURL,
		APIKey:         apiKey,
		Prompt:         prompt,
		SelectedModels: selectedModels,
		Results:        make(map[string]*TestResult),
		ModelStates:    make(map[string]bool),
		Concurrency:    concurrency,
		ModelChan:      make(chan string, 100),
		Done:           make(chan struct{}),
	}
}

// testWorker is a worker that tests models from the model channel
func (m *AppModel) testWorker() {
	// Create a new API client for each worker to avoid concurrent access issues
	client := NewAPIClient()

	for model := range m.ModelChan {
		m.ModelStates[model] = true // mark as testing

		// Test the model
		result, err := client.TestModel(m.BaseURL, m.APIKey, model, m.Prompt)
		if err != nil {
			// This shouldn't happen as TestModel returns a result even on error
			result = &TestResult{
				Model:      model,
				Status:     "Error",
				Latency:    0,
				Response:   "",
				LastUpdate: time.Now(),
				Error:      err.Error(),
			}
		}

		// Send the result - we'll handle this differently since we don't have direct access to program
		// For now, we'll store the result directly
		m.Results[model] = result
		m.ModelStates[model] = false // finished testing
	}
}

// Init initializes the model
func (m *AppModel) Init() tea.Cmd {
	// Initialize results for all selected models
	for _, model := range m.SelectedModels {
		m.Results[model] = &TestResult{
			Model:      model,
			Status:     "Waiting",
			Latency:    0,
			Response:   "",
			LastUpdate: time.Now(),
		}
	}

	return tea.Batch(
		tea.EnterAltScreen,
		func() tea.Msg {
			// Start testing after initialization
			return StartTestingMsg{}
		},
		// Add a ticker to refresh the UI every 500ms
		tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
			return RefreshMsg{}
		}),
	)
}

// Update updates the model based on messages
func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.ScrollOffset > 0 {
				m.ScrollOffset--
			}
		case "down", "j":
			visibleRows := m.Height - 6 // account for header and title
			if m.ScrollOffset < len(m.SelectedModels)-visibleRows {
				m.ScrollOffset++
			}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

	case StartTestingMsg:
		// Start testing when we receive the start message
		// Start testing workers
		for i := 0; i < m.Concurrency; i++ {
			go m.testWorker()
		}

		// Queue selected models for testing
		go func() {
			for _, model := range m.SelectedModels {
				m.ModelChan <- model
			}
		}()

		return m, nil

	case RefreshMsg:
		// Refresh the UI by scheduling another refresh
		return m, tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
			return RefreshMsg{}
		})

	case ResultMsg:
		model := msg.Model
		result := msg.Result
		if existing, ok := m.Results[model]; ok {
			existing.mu.Lock()
			existing.Status = result.Status
			existing.Latency = result.Latency
			existing.Response = result.Response
			existing.LastUpdate = result.LastUpdate
			existing.Error = result.Error
			existing.mu.Unlock()
		} else {
			m.Results[model] = result
		}
		m.ModelStates[model] = false // finished testing

		// Check if all models are done and start next test if so
		tester := NewTester(nil, m)
		tester.CheckAllDone()
	}

	return m, nil
}

// View renders the model
func (m *AppModel) View() string {
	if len(m.SelectedModels) == 0 {
		return titleStyle.Render("LLM API Testing Tool") + "\n\nNo models to test yet..."
	}

	var s strings.Builder
	s.WriteString(titleStyle.Render("LLM API Testing Tool") + "\n")

	// Create headers
	modelColWidth := max(15, m.Width/4) - 2
	statusColWidth := max(10, m.Width/8) - 2
	latencyColWidth := max(12, m.Width/6) - 2
	responseColWidth := m.Width - modelColWidth - statusColWidth - latencyColWidth - 6 - 8 // account for borders and spacing

	headers := tableHeaderStyle.Render(fmt.Sprintf("%-*s │ %-*s │ %-*s │ %s",
		modelColWidth, "MODEL",
		statusColWidth, "STATUS",
		latencyColWidth, "LATENCY",
		"RESPONSE",
	))
	s.WriteString(headers + "\n")

	// Sort selected models alphabetically
	sortedModels := make([]string, len(m.SelectedModels))
	copy(sortedModels, m.SelectedModels)
	sort.Strings(sortedModels)

	// Calculate visible range
	start := m.ScrollOffset
	visibleRows := m.Height - 6
	end := start + visibleRows - 1 // -1 to account for header
	if end > len(sortedModels)-1 {
		end = len(sortedModels) - 1
	}

	// Render table rows
	for i := start; i <= end && i < len(sortedModels); i++ {
		modelName := sortedModels[i]
		result, exists := m.Results[modelName]

		status := "Waiting"
		statusStyle := tableCellStyle
		if exists && result != nil {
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
		if exists && result != nil {
			result.mu.RLock()
			latency = fmt.Sprintf("%.2f ms", float64(result.Latency)/float64(1000000))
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
		len(sortedModels), m.Concurrency))

	return s.String()
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// truncateString truncates a string to a maximum length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return strings.Repeat(".", maxLen)
	}
	return s[:maxLen-3] + "..."
}
