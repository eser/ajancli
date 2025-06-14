package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eser/ajancli/pkg/config"
)

var (
	ErrProjectInitFailed = errors.New("project initialization failed")
	ErrInvalidPath       = errors.New("invalid project path")
)

// ProjectInfo contains information about an initialized project
type ProjectInfo struct {
	ConfigPath    string
	ComponentsDir string
	PkgDir        string
	Registry      string
}

// Initialize initializes a new ajancli project
func Initialize(projectPath, registryURL string) (*ProjectInfo, error) {
	// Validate project path
	if projectPath == "" {
		return nil, fmt.Errorf("%w: project path cannot be empty", ErrInvalidPath)
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to resolve project path: %w", ErrInvalidPath, err)
	}

	// Create project directory if it doesn't exist
	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, fmt.Errorf("%w: failed to create project directory: %w", ErrProjectInitFailed, err)
	}

	// Create default configuration
	cfg := &config.Config{
		Registry:      registryURL,
		ComponentsDir: "pkg",
		PkgDir:        "pkg",
		Installed:     []string{},
		Metadata:      make(map[string]string),
	}

	// Set metadata
	cfg.Metadata["created_by"] = "ajancli"
	cfg.Metadata["version"] = "1.0.0"

	// Create pkg directory
	pkgDir := filepath.Join(absPath, cfg.PkgDir)
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		return nil, fmt.Errorf("%w: failed to create pkg directory: %w", ErrProjectInitFailed, err)
	}

	// Create .gitkeep file in pkg directory to ensure it's tracked by git
	gitkeepPath := filepath.Join(pkgDir, ".gitkeep")
	if err := createGitkeepFile(gitkeepPath); err != nil {
		return nil, fmt.Errorf("%w: failed to create .gitkeep file: %w", ErrProjectInitFailed, err)
	}

	// Save configuration
	if err := cfg.Save(absPath); err != nil {
		return nil, fmt.Errorf("%w: failed to save configuration: %w", ErrProjectInitFailed, err)
	}

	return &ProjectInfo{
		ConfigPath:    filepath.Join(absPath, config.ConfigFileName),
		ComponentsDir: filepath.Join(absPath, cfg.ComponentsDir),
		PkgDir:        filepath.Join(absPath, cfg.PkgDir),
		Registry:      cfg.Registry,
	}, nil
}

// LoadProject loads an existing project configuration
func LoadProject(projectPath string) (*ProjectInfo, error) {
	cfg, err := config.Load(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load project: %w", err)
	}

	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve project path: %w", err)
	}

	return &ProjectInfo{
		ConfigPath:    filepath.Join(absPath, config.ConfigFileName),
		ComponentsDir: filepath.Join(absPath, cfg.ComponentsDir),
		PkgDir:        filepath.Join(absPath, cfg.PkgDir),
		Registry:      cfg.Registry,
	}, nil
}

// ValidateProject validates that a project is properly set up
func ValidateProject(projectPath string) error {
	// Check if config file exists
	configPath := filepath.Join(projectPath, config.ConfigFileName)
	if !fileExists(configPath) {
		return fmt.Errorf("ajancli configuration not found. Run 'ajancli init' to initialize the project")
	}

	// Load and validate config
	cfg, err := config.Load(projectPath)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Check if pkg directory exists
	pkgDir := filepath.Join(projectPath, cfg.PkgDir)
	if !dirExists(pkgDir) {
		return fmt.Errorf("pkg directory not found: %s", pkgDir)
	}

	return nil
}

// GetProjectStructure returns the directory structure of the project
func GetProjectStructure(projectPath string) (map[string][]string, error) {
	cfg, err := config.Load(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load project config: %w", err)
	}

	structure := make(map[string][]string)

	// Walk through the pkg directory
	pkgDir := filepath.Join(projectPath, cfg.PkgDir)
	err = filepath.Walk(pkgDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the root pkg directory
		if path == pkgDir {
			return nil
		}

		// Get relative path from pkg directory
		relPath, err := filepath.Rel(pkgDir, path)
		if err != nil {
			return err
		}

		// Get the parent directory
		parentDir := filepath.Dir(relPath)
		if parentDir == "." {
			parentDir = "/"
		}

		// Add to structure
		if info.IsDir() {
			structure[relPath] = []string{}
		} else {
			structure[parentDir] = append(structure[parentDir], filepath.Base(relPath))
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk project structure: %w", err)
	}

	return structure, nil
}

// createGitkeepFile creates a .gitkeep file
func createGitkeepFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString("# This file ensures the directory is tracked by git\n")
	return err
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// dirExists checks if a directory exists
func dirExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return info.IsDir()
}
