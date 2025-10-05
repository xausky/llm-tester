package internal

import (
	"fmt"
	"strings"
)

const (
	DefaultPrompt      = "Hello, please provide a brief introduction of yourself."
	DefaultConcurrency = 3
)

// Config holds the application configuration
type Config struct {
	BaseURL     string
	APIKey      string
	Prompt      string
	Concurrency int
	Interactive bool
}

// NewConfig creates a new configuration with default values
func NewConfig() *Config {
	return &Config{
		Prompt:      DefaultPrompt,
		Concurrency: DefaultConcurrency,
		Interactive: false,
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.BaseURL == "" {
		return fmt.Errorf("base URL cannot be empty")
	}
	if c.APIKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}
	return nil
}

// Normalize normalizes the configuration values
func (c *Config) Normalize() {
	// Trim trailing slash from base URL
	c.BaseURL = strings.TrimSuffix(strings.TrimSpace(c.BaseURL), "/")
}

// ShouldUseInteractiveMode determines if interactive mode should be used
func (c *Config) ShouldUseInteractiveMode() bool {
	return c.BaseURL == "" || c.APIKey == "" || c.Interactive
}

// String returns a string representation of the configuration
func (c *Config) String() string {
	return fmt.Sprintf("Config{BaseURL: %s, Prompt: %s, Concurrency: %d, Interactive: %v}",
		c.BaseURL, c.Prompt, c.Concurrency, c.Interactive)
}
