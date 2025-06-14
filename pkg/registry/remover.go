package registry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eser/ajancli/pkg/config"
)

var (
	ErrRemovalFailed = errors.New("removal failed")
)

// Remover handles component removal
type Remover struct {
	config *config.Config
}

// NewRemover creates a new remover
func NewRemover(cfg *config.Config) *Remover {
	return &Remover{
		config: cfg,
	}
}

// Remove removes a component and its files
func (r *Remover) Remove(name string, component Component) error {
	projectPath := "."

	// Remove each file/folder
	for _, file := range component.Files {
		targetPath := filepath.Join(projectPath, file.Target)

		if err := r.removeFileOrFolder(targetPath, file.Kind); err != nil {
			return fmt.Errorf("%w: failed to remove %q: %w", ErrRemovalFailed, file.Target, err)
		}
	}

	// Update config to remove component from installed list
	r.config.RemoveInstalledComponent(name)
	if err := r.config.Save(projectPath); err != nil {
		return fmt.Errorf("%w: failed to save config: %w", ErrRemovalFailed, err)
	}

	return nil
}

// removeFileOrFolder removes a file or folder based on its kind
func (r *Remover) removeFileOrFolder(path, kind string) error {
	// Check if path exists
	if !pathExists(path) {
		// Already removed or never existed
		return nil
	}

	switch kind {
	case "file":
		return os.Remove(path)
	case "folder":
		return os.RemoveAll(path)
	default:
		return fmt.Errorf("unsupported file kind: %q", kind)
	}
}

// pathExists checks if a path exists
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// CleanupEmptyDirs removes empty directories after component removal
func (r *Remover) CleanupEmptyDirs(component Component) error {
	projectPath := "."

	// Collect all parent directories
	var dirs []string
	for _, file := range component.Files {
		targetPath := filepath.Join(projectPath, file.Target)
		dir := filepath.Dir(targetPath)
		dirs = append(dirs, dir)
	}

	// Remove duplicates and sort by depth (deepest first)
	uniqueDirs := removeDuplicates(dirs)

	// Try to remove empty directories from deepest to shallowest
	for _, dir := range uniqueDirs {
		if isEmpty, err := isDirEmpty(dir); err == nil && isEmpty {
			// Only remove if it's within the pkg directory to be safe
			if filepath.HasPrefix(dir, filepath.Join(projectPath, r.config.PkgDir)) {
				os.Remove(dir) // Ignore errors, might not be empty due to other files
			}
		}
	}

	return nil
}

// isDirEmpty checks if a directory is empty
func isDirEmpty(dir string) (bool, error) {
	f, err := os.Open(dir)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == nil {
		return false, nil // Directory has at least one entry
	}

	if os.IsNotExist(err) {
		return true, nil // Directory doesn't exist (effectively empty)
	}

	return true, nil // Directory is empty
}

// removeDuplicates removes duplicate strings from a slice
func removeDuplicates(strings []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, str := range strings {
		if !seen[str] {
			seen[str] = true
			result = append(result, str)
		}
	}

	return result
}
