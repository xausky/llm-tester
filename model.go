package main

import (
	tea "github.com/charmbracelet/bubbletea"
)

// model represents the application state and logic.
// All the heavy logic has been extracted from main.go into this file.
// The type is intentionally similar to the original implementation.
// It is kept minimal for clarity.

type model struct {
	baseURL        string
	apiKey         string
	prompt         string
	selectedModels []string
	results        map[string]*TestResult
	modelStates    map[string]bool
	concurrency    int
	modelChan      chan string
	done           chan struct{}
	program        *tea.Program
	width, height  int
	scrollOffset   int
}
