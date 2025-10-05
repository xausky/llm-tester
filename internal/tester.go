package internal

import (
	tea "github.com/charmbracelet/bubbletea"
	"time"
)

// Tester represents the model testing logic
type Tester struct {
	client  *APIClient
	model   *AppModel
	program *tea.Program
}

// NewTester creates a new tester
func NewTester(client *APIClient, model *AppModel) *Tester {
	return &Tester{
		client: client,
		model:  model,
	}
}

// SetProgram sets the tea program for sending messages
func (t *Tester) SetProgram(program *tea.Program) {
	t.program = program
}

// StartTesting initializes and starts the testing process
func (t *Tester) StartTesting() tea.Cmd {
	return func() tea.Msg {
		// Start testing workers
		for i := 0; i < t.model.Concurrency; i++ {
			go t.testWorker()
		}

		// Queue selected models for testing
		go func() {
			for _, model := range t.model.SelectedModels {
				t.model.ModelChan <- model
			}
		}()

		return nil
	}
}

// testWorker is a worker that tests models from the model channel
func (t *Tester) testWorker() {
	// Create a new API client for each worker to avoid concurrent access issues
	client := NewAPIClient()

	for model := range t.model.ModelChan {
		t.model.ModelStates[model] = true // mark as testing

		// Test the model
		result, err := client.TestModel(t.model.BaseURL, t.model.APIKey, model, t.model.Prompt)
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

		// Send the result
		t.program.Send(ResultMsg{Model: model, Result: result})
	}
}

// CheckAllDone checks if all models have finished testing
func (t *Tester) CheckAllDone() {
	if len(t.model.Results) != len(t.model.SelectedModels) {
		return
	}

	done := true
	for _, model := range t.model.SelectedModels {
		if t.model.ModelStates[model] {
			done = false
			break
		}
	}

	if done {
		// Add one more event to queue to indicate completion
		select {
		case <-t.model.Done:
			// already notified or shutting down
		default:
			close(t.model.Done)
		}
	}
}

// getCurrentTime returns the current time
func getCurrentTime() interface{} {
	// This is a placeholder for time.Now() to make testing easier
	return time.Now()
}
