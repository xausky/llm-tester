package main

import (
	"fmt"
	"os"

	"github.com/xausky/llm-tester/internal"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Parse command line flags
	config := internal.ParseFlags()

	// If URL or Key is empty, or interactive mode is explicitly requested, use interactive input
	if config.ShouldUseInteractiveMode() {
		err := internal.RunInteractiveForm(config)
		if err != nil || config.BaseURL == "" || config.APIKey == "" {
			if err != nil {
				fmt.Printf("Form error: %v\n", err)
			}
			os.Exit(1)
		}
	}

	// Validate required parameters
	if err := config.Validate(); err != nil {
		fmt.Printf("Error: %v\n", err)
		internal.PrintUsage()
		os.Exit(1)
	}

	// Normalize configuration
	config.Normalize()

	fmt.Println("Fetching available models...")

	// Create API client
	apiClient := internal.NewAPIClient()

	// Fetch all models from the API
	models, err := apiClient.LoadModels(config.BaseURL, config.APIKey)
	if err != nil {
		fmt.Printf("Error loading models: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d models.\n", len(models))

	if len(models) == 0 {
		fmt.Println("No models found in the API. Exiting.")
		os.Exit(0)
	}

	// Allow the user to select models to test
	selectedModels, err := internal.RunModelSelector(models)
	if err != nil {
		fmt.Printf("Model selection error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSelected %d models for testing.\n", len(selectedModels))
	fmt.Printf("Starting UI... Press 'q' to quit\n")

	// Create application model
	appModel := internal.NewAppModel(config.BaseURL, config.APIKey, config.Prompt, selectedModels, config.Concurrency)

	// Create and run the program
	program := tea.NewProgram(appModel, tea.WithAltScreen())

	// Run the program
	_, err = program.Run()
	if err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
