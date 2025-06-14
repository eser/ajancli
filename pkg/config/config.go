package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	ConfigFileName = "ajancli.json"
)

var (
	ErrConfigNotFound = errors.New("configuration file not found")
	ErrInvalidConfig  = errors.New("invalid configuration")
)

// Config represents the project configuration
type Config struct {
	Registry      string            `json:"registry"`
	ComponentsDir string            `json:"componentsDir"`
	PkgDir        string            `json:"pkgDir"`
	Installed     []string          `json:"installed,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

// Load loads the configuration from the specified directory
func Load(projectPath string) (*Config, error) {
	configPath := filepath.Join(projectPath, ConfigFileName)

	if !fileExists(configPath) {
		return nil, fmt.Errorf("%w (path=%q)", ErrConfigNotFound, configPath)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}

	// Set default values if not provided
	if config.ComponentsDir == "" {
		config.ComponentsDir = "pkg"
	}
	if config.PkgDir == "" {
		config.PkgDir = "pkg"
	}
	if config.Installed == nil {
		config.Installed = []string{}
	}
	if config.Metadata == nil {
		config.Metadata = make(map[string]string)
	}

	return &config, nil
}

// Save saves the configuration to the specified directory
func (c *Config) Save(projectPath string) error {
	configPath := filepath.Join(projectPath, ConfigFileName)

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// ProjectExists checks if an ajancli project exists in the specified directory
func ProjectExists(projectPath string) (bool, error) {
	configPath := filepath.Join(projectPath, ConfigFileName)
	return fileExists(configPath), nil
}

// AddInstalledComponent adds a component to the installed list
func (c *Config) AddInstalledComponent(name string) {
	// Check if already installed
	for _, installed := range c.Installed {
		if installed == name {
			return
		}
	}
	c.Installed = append(c.Installed, name)
}

// RemoveInstalledComponent removes a component from the installed list
func (c *Config) RemoveInstalledComponent(name string) {
	for i, installed := range c.Installed {
		if installed == name {
			c.Installed = append(c.Installed[:i], c.Installed[i+1:]...)
			return
		}
	}
}

// IsComponentInstalled checks if a component is in the installed list
func (c *Config) IsComponentInstalled(name string) bool {
	for _, installed := range c.Installed {
		if installed == name {
			return true
		}
	}
	return false
}

// GetPkgPath returns the full path to the pkg directory
func (c *Config) GetPkgPath(projectPath string) string {
	return filepath.Join(projectPath, c.PkgDir)
}

// GetComponentsPath returns the full path to the components directory
func (c *Config) GetComponentsPath(projectPath string) string {
	return filepath.Join(projectPath, c.ComponentsDir)
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
