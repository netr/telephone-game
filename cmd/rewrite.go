package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/netr/telephone-game/internal/openai"
	"github.com/netr/telephone-game/internal/runner"
	"github.com/netr/telephone-game/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// rewriteCmd represents the rewrite command
var rewriteCmd = &cobra.Command{
	Use:   "rewrite",
	Short: "Interactive text rewriting tool with multiple modes",
	Long: `Launch an interactive terminal interface for rewriting text using AI.

The rewrite tool provides multiple modes for different use cases:
- TTS Cleanup: Improve text transcribed from text-to-speech
- More modes coming soon...

Navigate through modes, input your text, and get AI-powered rewrites.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get OpenAI configuration
		apiKey := viper.GetString("openai.api_key")

		// Check if API key is missing or invalid
		if apiKey == "" || apiKey == "test" || apiKey == "your-openai-api-key-here" || len(apiKey) < 10 {
			// Prompt user to set up OpenAI API key
			fmt.Println("🔑 OpenAI API Key Required")
			fmt.Println()
			if apiKey != "" {
				fmt.Printf("Current API key '%s' appears to be invalid or a placeholder.\n", apiKey)
			}
			fmt.Println("The rewrite tool requires a valid OpenAI API key to function.")
			fmt.Println("You can get one at: https://platform.openai.com/api-keys")
			fmt.Println()

			// Prompt for API key
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("Enter your OpenAI API key: ")
			apiKey, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read API key: %w", err)
			}

			apiKey = strings.TrimSpace(apiKey)
			if apiKey == "" {
				return fmt.Errorf("API key cannot be empty")
			}

			// Save to config file
			if err := saveAPIKeyToConfig(apiKey); err != nil {
				fmt.Printf("Warning: Could not save API key to config: %v\n", err)
				fmt.Println("You can manually set TELEPHONE_OPENAI_API_KEY environment variable")
			} else {
				fmt.Println("✅ API key saved to ~/.telephone-game.yaml")
			}

			// Set in viper for this session
			viper.Set("openai.api_key", apiKey)
		}

		// Use real OpenAI runner
		model := viper.GetString("openai.model")
		if model == "" {
			model = "gpt-5-2025-08-07" // default - GPT-5 model
		}

		client := openai.NewClient(apiKey, model)
		textRunner := runner.NewOpenAIRunner(client)

		fmt.Println("Starting Telephone Game Rewrite Tool...")
		return tui.RunRewrite(textRunner)
	},
}

// ConfigFile represents the structure of the YAML config file
type ConfigFile struct {
	OpenAI *OpenAIConfig `yaml:"openai,omitempty"`
	TUI    *TUIConfig    `yaml:"tui,omitempty"`
	Debug  *bool         `yaml:"debug,omitempty"`
}

type OpenAIConfig struct {
	APIKey      string  `yaml:"api_key,omitempty"`
	Model       string  `yaml:"model,omitempty"`
	MaxTokens   int     `yaml:"max_tokens,omitempty"`
	Temperature float64 `yaml:"temperature,omitempty"`
}

type TUIConfig struct {
	Theme     string `yaml:"theme,omitempty"`
	Animation bool   `yaml:"animation,omitempty"`
	FPS       int    `yaml:"fps,omitempty"`
}

// saveAPIKeyToConfig saves the API key to the user's config file, preserving existing settings
func saveAPIKeyToConfig(apiKey string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("could not get home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".telephone-game.yaml")

	// Read existing config if it exists
	var config ConfigFile
	if data, err := os.ReadFile(configPath); err == nil {
		// File exists, parse it
		if err := yaml.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("failed to parse existing config: %w", err)
		}
	}

	// Ensure OpenAI section exists
	if config.OpenAI == nil {
		config.OpenAI = &OpenAIConfig{}
	}

	// Update the API key
	config.OpenAI.APIKey = apiKey

	// Set defaults for new fields if they don't exist
	if config.OpenAI.Model == "" {
		config.OpenAI.Model = "gpt-5-2025-08-07"
	}
	if config.OpenAI.MaxTokens == 0 {
		config.OpenAI.MaxTokens = 1000
	}
	if config.OpenAI.Temperature == 0 {
		config.OpenAI.Temperature = 0.7
	}

	// Set TUI defaults if section doesn't exist
	if config.TUI == nil {
		config.TUI = &TUIConfig{
			Theme:     "default",
			Animation: true,
			FPS:       60,
		}
	}

	// Set debug default if not set
	if config.Debug == nil {
		debug := false
		config.Debug = &debug
	}

	// Marshal back to YAML
	data, err := yaml.Marshal(&config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Add header comment
	header := "# Telephone Game Configuration\n# This file is automatically managed\n\n"
	finalContent := header + string(data)

	// Write to file with secure permissions
	return os.WriteFile(configPath, []byte(finalContent), 0600)
}

func init() {
	rootCmd.AddCommand(rewriteCmd)
}
