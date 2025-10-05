package internal

import (
	"flag"
	"fmt"

	"github.com/charmbracelet/huh"
)

// ParseFlags parses command line flags and returns a config
func ParseFlags() *Config {
	config := NewConfig()

	flag.StringVar(&config.BaseURL, "url", "", "API Base URL (required)")
	flag.StringVar(&config.APIKey, "key", "", "API Key (required)")
	flag.StringVar(&config.Prompt, "prompt", DefaultPrompt, "Test prompt")
	flag.IntVar(&config.Concurrency, "concurrency", DefaultConcurrency, "Number of concurrent tests")
	flag.BoolVar(&config.Interactive, "interactive", false, "Use interactive mode")
	flag.Parse()

	return config
}

// RunInteractiveForm runs the interactive form to get user input
func RunInteractiveForm(config *Config) error {
	var baseURLStr, apiKeyStr, promptStr string

	baseURLStr = config.BaseURL
	apiKeyStr = config.APIKey
	promptStr = config.Prompt

	// Create the interactive form
	form := huh.NewForm(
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
				Placeholder(DefaultPrompt).
				Value(&promptStr),
		),
	)

	// Run the form
	err := form.Run()
	if err != nil {
		return fmt.Errorf("form error: %w", err)
	}

	// Update config with form values
	config.BaseURL = baseURLStr
	config.APIKey = apiKeyStr
	config.Prompt = promptStr

	return nil
}

// RunModelSelector runs the model selection form
func RunModelSelector(models []string) ([]string, error) {
	var selectedModels []string

	// Create options for the multi-select
	modelOptions := make([]huh.Option[string], len(models))
	for i, model := range models {
		modelOptions[i] = huh.NewOption(model, model)
	}

	// Create the model selection form
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Choose Models to Test").
				Description("Select one or more models to test").
				Options(modelOptions...).
				Value(&selectedModels),
		),
	)

	// Run the form
	err := form.Run()
	if err != nil {
		return nil, fmt.Errorf("model selection error: %w", err)
	}

	// If no models were selected, use all models
	if len(selectedModels) == 0 {
		selectedModels = models
	}

	return selectedModels, nil
}

// PrintUsage prints the usage information
func PrintUsage() {
	fmt.Println("Usage: llm-tester --url <API_URL> --key <API_KEY> [options]")
	fmt.Println("Or use --interactive for interactive mode")
	fmt.Println("\nOptions:")
	flag.PrintDefaults()
}
