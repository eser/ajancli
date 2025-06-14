package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eser/ajancli/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load(t *testing.T) {
	t.Run("load existing config", func(t *testing.T) {
		t.Parallel()

		// Create temporary directory
		tempDir := t.TempDir()

		// Create config file
		configContent := `{
			"registry": "https://example.com/registry.json",
			"componentsDir": "components",
			"pkgDir": "pkg",
			"installed": ["test-component"],
			"metadata": {"version": "1.0.0"}
		}`

		configPath := filepath.Join(tempDir, config.ConfigFileName)
		err := os.WriteFile(configPath, []byte(configContent), 0644)
		require.NoError(t, err)

		// Load config
		cfg, err := config.Load(tempDir)
		require.NoError(t, err)

		// Assert values
		assert.Equal(t, "https://example.com/registry.json", cfg.Registry)
		assert.Equal(t, "components", cfg.ComponentsDir)
		assert.Equal(t, "pkg", cfg.PkgDir)
		assert.Equal(t, []string{"test-component"}, cfg.Installed)
		assert.Equal(t, "1.0.0", cfg.Metadata["version"])
	})

	t.Run("config not found", func(t *testing.T) {
		t.Parallel()

		tempDir := t.TempDir()

		_, err := config.Load(tempDir)
		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrConfigNotFound)
	})

	t.Run("invalid config", func(t *testing.T) {
		t.Parallel()

		tempDir := t.TempDir()

		// Create invalid config file
		configPath := filepath.Join(tempDir, config.ConfigFileName)
		err := os.WriteFile(configPath, []byte("invalid json"), 0644)
		require.NoError(t, err)

		_, err = config.Load(tempDir)
		assert.Error(t, err)
		assert.ErrorIs(t, err, config.ErrInvalidConfig)
	})
}

func TestConfig_Save(t *testing.T) {
	t.Run("save config", func(t *testing.T) {
		t.Parallel()

		tempDir := t.TempDir()

		cfg := &config.Config{
			Registry:      "https://example.com/registry.json",
			ComponentsDir: "components",
			PkgDir:        "pkg",
			Installed:     []string{"test-component"},
			Metadata:      map[string]string{"version": "1.0.0"},
		}

		err := cfg.Save(tempDir)
		require.NoError(t, err)

		// Verify file was created
		configPath := filepath.Join(tempDir, config.ConfigFileName)
		assert.FileExists(t, configPath)

		// Load and verify content
		loadedCfg, err := config.Load(tempDir)
		require.NoError(t, err)
		assert.Equal(t, cfg.Registry, loadedCfg.Registry)
		assert.Equal(t, cfg.ComponentsDir, loadedCfg.ComponentsDir)
		assert.Equal(t, cfg.PkgDir, loadedCfg.PkgDir)
		assert.Equal(t, cfg.Installed, loadedCfg.Installed)
		assert.Equal(t, cfg.Metadata, loadedCfg.Metadata)
	})
}

func TestConfig_ProjectExists(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(string) error
		expected bool
	}{
		{
			name: "project exists",
			setup: func(dir string) error {
				cfg := &config.Config{
					Registry: "https://example.com/registry.json",
					PkgDir:   "pkg",
				}
				return cfg.Save(dir)
			},
			expected: true,
		},
		{
			name:     "project does not exist",
			setup:    func(dir string) error { return nil },
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tempDir := t.TempDir()

			err := tt.setup(tempDir)
			require.NoError(t, err)

			exists, err := config.ProjectExists(tempDir)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, exists)
		})
	}
}

func TestConfig_ComponentManagement(t *testing.T) {
	t.Run("add and remove installed component", func(t *testing.T) {
		t.Parallel()

		cfg := &config.Config{
			Installed: []string{},
		}

		// Add component
		cfg.AddInstalledComponent("test-component")
		assert.Contains(t, cfg.Installed, "test-component")

		// Add same component again (should not duplicate)
		cfg.AddInstalledComponent("test-component")
		assert.Len(t, cfg.Installed, 1)

		// Add another component
		cfg.AddInstalledComponent("another-component")
		assert.Len(t, cfg.Installed, 2)
		assert.Contains(t, cfg.Installed, "another-component")

		// Check if component is installed
		assert.True(t, cfg.IsComponentInstalled("test-component"))
		assert.True(t, cfg.IsComponentInstalled("another-component"))
		assert.False(t, cfg.IsComponentInstalled("non-existent"))

		// Remove component
		cfg.RemoveInstalledComponent("test-component")
		assert.NotContains(t, cfg.Installed, "test-component")
		assert.Contains(t, cfg.Installed, "another-component")
		assert.Len(t, cfg.Installed, 1)

		// Remove non-existent component (should not error)
		cfg.RemoveInstalledComponent("non-existent")
		assert.Len(t, cfg.Installed, 1)
	})
}

func TestConfig_Paths(t *testing.T) {
	t.Run("get paths", func(t *testing.T) {
		t.Parallel()

		projectPath := "/test/project"
		cfg := &config.Config{
			ComponentsDir: "components",
			PkgDir:        "pkg",
		}

		expectedPkgPath := filepath.Join(projectPath, "pkg")
		expectedComponentsPath := filepath.Join(projectPath, "components")

		assert.Equal(t, expectedPkgPath, cfg.GetPkgPath(projectPath))
		assert.Equal(t, expectedComponentsPath, cfg.GetComponentsPath(projectPath))
	})
}
