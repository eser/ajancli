package registry

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/eser/ajancli/pkg/config"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/schollz/progressbar/v3"
)

var (
	ErrInstallationFailed  = errors.New("installation failed")
	ErrUnsupportedProvider = errors.New("unsupported provider")
	ErrDependencyFailed    = errors.New("dependency installation failed")
)

// Installer handles component installation
type Installer struct {
	config     *config.Config
	overwrite  bool
	httpClient *http.Client
}

// NewInstaller creates a new installer
func NewInstaller(cfg *config.Config, overwrite bool) *Installer {
	return &Installer{
		config:    cfg,
		overwrite: overwrite,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Install installs a component
func (i *Installer) Install(name string, component Component, customPath string) error {
	projectPath := "."
	if customPath != "" {
		projectPath = customPath
	}

	// Create target directories if they don't exist
	for _, file := range component.Files {
		targetPath := filepath.Join(projectPath, file.Target)
		targetDir := filepath.Dir(targetPath)

		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return fmt.Errorf("%w: failed to create directory %q: %w", ErrInstallationFailed, targetDir, err)
		}
	}

	// Install each file
	for _, file := range component.Files {
		if err := i.installFile(projectPath, file); err != nil {
			return fmt.Errorf("%w: failed to install file %q: %w", ErrInstallationFailed, file.Target, err)
		}
	}

	// Update config with installed component
	i.config.AddInstalledComponent(name)
	if err := i.config.Save(projectPath); err != nil {
		return fmt.Errorf("%w: failed to save config: %w", ErrInstallationFailed, err)
	}

	return nil
}

// installFile installs a single file based on its provider type
func (i *Installer) installFile(projectPath string, file ComponentFile) error {
	targetPath := filepath.Join(projectPath, file.Target)

	// Check if file exists and overwrite is not enabled
	if !i.overwrite && fileExists(targetPath) {
		return fmt.Errorf("file %q already exists (use --overwrite to replace)", targetPath)
	}

	switch file.Provider {
	case "github":
		return i.installFromGitHub(file, targetPath)
	default:
		return fmt.Errorf("%w: %q", ErrUnsupportedProvider, file.Provider)
	}
}

// installFromGitHub installs a file or folder from GitHub
func (i *Installer) installFromGitHub(file ComponentFile, targetPath string) error {
	// Parse GitHub URL to extract repo, path, and branch/tag
	repoInfo, err := parseGitHubURL(file.Source)
	if err != nil {
		return fmt.Errorf("failed to parse GitHub URL: %w", err)
	}

	if file.Kind == "file" {
		return i.downloadGitHubFile(repoInfo, targetPath)
	} else if file.Kind == "folder" {
		return i.cloneGitHubFolder(repoInfo, targetPath)
	}

	return fmt.Errorf("unsupported file kind: %q", file.Kind)
}

// downloadGitHubFile downloads a single file from GitHub
func (i *Installer) downloadGitHubFile(repoInfo *GitHubRepoInfo, targetPath string) error {
	// Convert to raw GitHub URL
	rawURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s",
		repoInfo.Owner, repoInfo.Repo, repoInfo.Ref, repoInfo.Path)

	resp, err := i.httpClient.Get(rawURL)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download file: HTTP %d", resp.StatusCode)
	}

	// Create target file
	outFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("failed to create target file: %w", err)
	}
	defer outFile.Close()

	// Create progress bar
	bar := progressbar.DefaultBytes(
		resp.ContentLength,
		fmt.Sprintf("Downloading %s", filepath.Base(targetPath)),
	)

	// Copy with progress
	_, err = io.Copy(io.MultiWriter(outFile, bar), resp.Body)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// cloneGitHubFolder clones a specific folder from GitHub
func (i *Installer) cloneGitHubFolder(repoInfo *GitHubRepoInfo, targetPath string) error {
	// Create temporary directory for cloning
	tempDir, err := os.MkdirTemp("", "ajancli-clone-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Clone repository
	repoURL := fmt.Sprintf("https://github.com/%s/%s.git", repoInfo.Owner, repoInfo.Repo)

	_, err = git.PlainClone(tempDir, false, &git.CloneOptions{
		URL:           repoURL,
		ReferenceName: plumbing.ReferenceName(fmt.Sprintf("refs/heads/%s", repoInfo.Ref)),
		SingleBranch:  true,
		Depth:         1,
	})
	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	// Copy the specific folder
	sourcePath := filepath.Join(tempDir, repoInfo.Path)
	if !fileExists(sourcePath) {
		return fmt.Errorf("source path %q not found in repository", repoInfo.Path)
	}

	return copyDir(sourcePath, targetPath)
}

// GitHubRepoInfo contains parsed GitHub repository information
type GitHubRepoInfo struct {
	Owner string
	Repo  string
	Ref   string // branch or tag
	Path  string
}

// parseGitHubURL parses a GitHub URL and extracts repository information
func parseGitHubURL(url string) (*GitHubRepoInfo, error) {
	// Handle both formats: github.com/owner/repo/tree/branch/path and https://github.com/owner/repo/tree/branch/path
	var parts []string

	if strings.HasPrefix(url, "https://github.com/") {
		parts = strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")
	} else if strings.HasPrefix(url, "github.com/") {
		parts = strings.Split(strings.TrimPrefix(url, "github.com/"), "/")
	} else {
		return nil, fmt.Errorf("invalid GitHub URL format: must start with 'github.com/' or 'https://github.com/'")
	}

	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid GitHub URL format")
	}

	if parts[2] != "tree" {
		return nil, fmt.Errorf("only tree URLs are supported")
	}

	return &GitHubRepoInfo{
		Owner: parts[0],
		Repo:  parts[1],
		Ref:   parts[3],
		Path:  strings.Join(parts[4:], "/"),
	}, nil
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate destination path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		// Copy file
		return copyFile(path, dstPath)
	})
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// InstallWithDependencies installs components and their dependencies in the correct order
func (i *Installer) InstallWithDependencies(registry *Registry, componentNames []string, customPath string) error {
	// Resolve dependencies
	installOrder, err := registry.ResolveDependencies(componentNames)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDependencyFailed, err)
	}

	// Get already installed components to avoid reinstalling
	installedComponents := make(map[string]bool)
	for _, name := range i.config.Installed {
		installedComponents[name] = true
	}

	// Install components in dependency order
	for _, name := range installOrder {
		// Skip if already installed and not forcing overwrite
		if installedComponents[name] && !i.overwrite {
			fmt.Printf("✓ %s (already installed)\n", name)
			continue
		}

		component, exists := registry.Components[name]
		if !exists {
			return fmt.Errorf("%w: component %q not found in registry", ErrInstallationFailed, name)
		}

		fmt.Printf("Installing component: %s\n", name)
		if err := i.Install(name, component, customPath); err != nil {
			return fmt.Errorf("%w: failed to install component %q: %w", ErrDependencyFailed, name, err)
		}

		fmt.Printf("✓ Installed: %s\n", name)

		// Mark as installed for this session
		installedComponents[name] = true
	}

	return nil
}
