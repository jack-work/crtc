package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds all application configuration
type Config struct {
	Azure  AzureConfig  `toml:"azure"`
	Editor EditorConfig `toml:"editor"`
	Theme  ThemeConfig  `toml:"theme"`
}

// AzureConfig holds Azure DevOps connection settings
type AzureConfig struct {
	Organization string `toml:"organization"`
	Project      string `toml:"project"`
}

// EditorConfig holds editor preferences
type EditorConfig struct {
	Command        string `toml:"command"`
	PreferExternal bool   `toml:"prefer_external"`
}

// ThemeConfig holds theme customizations (future use)
type ThemeConfig struct {
	// Future: custom color overrides
}

// DefaultConfig returns configuration with sensible defaults
func DefaultConfig() *Config {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "notepad" // Windows default; use "vim" on Unix
	}

	return &Config{
		Azure: AzureConfig{
			Organization: "",
			Project:      "",
		},
		Editor: EditorConfig{
			Command:        editor,
			PreferExternal: false,
		},
		Theme: ThemeConfig{},
	}
}

// Load reads configuration from the standard config path
// Falls back to defaults if file doesn't exist
func Load() (*Config, error) {
	cfg := DefaultConfig()

	configPath, err := getConfigPath()
	if err != nil {
		return cfg, nil // Return defaults on path error
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil // Return defaults if file doesn't exist
	}

	if _, err := toml.DecodeFile(configPath, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// getConfigPath returns the XDG-compliant config file path
func getConfigPath() (string, error) {
	// Try XDG_CONFIG_HOME first
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		// Fall back to ~/.config on Unix or %APPDATA% on Windows
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(configDir, "ado-review", "config.toml"), nil
}

// Save writes configuration to the standard config path
func (c *Config) Save() error {
	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	return encoder.Encode(c)
}
