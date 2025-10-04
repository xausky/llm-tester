package main

import (
	"sync"
	"time"
)

// TestResult holds the outcome of a single model test.

type TestResult struct {
	Model      string
	Status     string // "Testing", "Success", "Error", "Timeout"
	Latency    time.Duration
	Response   string
	LastUpdate time.Time
	Error      string
	mu         sync.RWMutex
}
