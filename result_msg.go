package main

// resultMsg is the message type used by the bubbletea loop to update results.
// It matches the original code but is defined here for clarity.
type resultMsg struct {
	model  string
	result *TestResult
}
