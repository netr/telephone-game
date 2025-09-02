package config

import (
	"github.com/spf13/viper"
)

// Config holds the application configuration
type Config struct {
	OpenAI OpenAIConfig `mapstructure:"openai"`
	TUI    TUIConfig    `mapstructure:"tui"`
	Debug  bool         `mapstructure:"debug"`
}

// OpenAIConfig holds OpenAI API configuration
type OpenAIConfig struct {
	APIKey      string  `mapstructure:"api_key"`
	Model       string  `mapstructure:"model"`
	MaxTokens   int     `mapstructure:"max_tokens"`
	Temperature float64 `mapstructure:"temperature"`
}

// TUIConfig holds TUI-specific configuration
type TUIConfig struct {
	Theme     string `mapstructure:"theme"`
	Animation bool   `mapstructure:"animation"`
	FPS       int    `mapstructure:"fps"`
}

// Load loads configuration from viper
func Load() (*Config, error) {
	// Set defaults
	setDefaults()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// OpenAI defaults
	viper.SetDefault("openai.model", "gpt-5-2025-08-07")
	viper.SetDefault("openai.max_tokens", 1000)
	viper.SetDefault("openai.temperature", 0.7)

	// TUI defaults
	viper.SetDefault("tui.theme", "default")
	viper.SetDefault("tui.animation", true)
	viper.SetDefault("tui.fps", 60)

	// General defaults
	viper.SetDefault("debug", false)
}
