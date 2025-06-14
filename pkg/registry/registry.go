package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrRegistryNotFound   = errors.New("registry not found")
	ErrInvalidRegistry    = errors.New("invalid registry format")
	ErrComponentNotFound  = errors.New("component not found")
	ErrCircularDependency = errors.New("circular dependency detected")
	ErrMissingDependency  = errors.New("missing dependency")
)

// Registry represents the component registry
type Registry struct {
	Components map[string]Component `json:"components"`
}

// Component represents a single component in the registry
type Component struct {
	Requires []string        `json:"requires,omitempty"` // dependencies that must be installed first
	Files    []ComponentFile `json:"files"`
}

// ComponentFile represents a file within a component
type ComponentFile struct {
	Kind     string `json:"kind"`     // "file" or "folder"
	Provider string `json:"provider"` // "github" or other providers
	Source   string `json:"source"`   // source URL or path
	Target   string `json:"target"`   // target path in the project
}

// Client handles registry operations
type Client struct {
	registryURL string
	httpClient  *http.Client
}

// NewClient creates a new registry client
func NewClient(registryURL string) *Client {
	return &Client{
		registryURL: registryURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Fetch retrieves the registry from the configured URL
func (c *Client) Fetch() (*Registry, error) {
	// Check if this is a file URL
	if strings.HasPrefix(c.registryURL, "file:") {
		return c.fetchFromFile()
	}

	// Handle HTTP/HTTPS URLs
	resp, err := c.httpClient.Get(c.registryURL)
	if err != nil {
		return nil, fmt.Errorf("%w (url=%q): %w", ErrRegistryNotFound, c.registryURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w (url=%q, status=%d)", ErrRegistryNotFound, c.registryURL, resp.StatusCode)
	}

	var registry Registry
	if err := json.NewDecoder(resp.Body).Decode(&registry); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRegistry, err)
	}

	return &registry, nil
}

// fetchFromFile retrieves the registry from a local file
func (c *Client) fetchFromFile() (*Registry, error) {
	// Parse the file URL
	parsedURL, err := url.Parse(c.registryURL)
	if err != nil {
		return nil, fmt.Errorf("%w (url=%q): failed to parse file URL: %w", ErrRegistryNotFound, c.registryURL, err)
	}

	// Get the file path from the URL
	filePath := parsedURL.Path

	// Handle relative paths - special case for file:./path format
	if strings.HasPrefix(c.registryURL, "file:./") {
		// Extract path after "file:./"
		filePath = strings.TrimPrefix(c.registryURL, "file:./")
		// Make it relative to current directory
		if !filepath.IsAbs(filePath) {
			var absErr error
			filePath, absErr = filepath.Abs(filePath)
			if absErr != nil {
				return nil, fmt.Errorf("%w (url=%q): failed to resolve file path: %w", ErrRegistryNotFound, c.registryURL, absErr)
			}
		}
	} else if parsedURL.Host == "" && !filepath.IsAbs(filePath) {
		// Handle other relative paths
		var absErr error
		filePath, absErr = filepath.Abs(filePath)
		if absErr != nil {
			return nil, fmt.Errorf("%w (url=%q): failed to resolve file path: %w", ErrRegistryNotFound, c.registryURL, absErr)
		}
	}

	// Read the file
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w (url=%q): file not found", ErrRegistryNotFound, c.registryURL)
		}
		return nil, fmt.Errorf("%w (url=%q): %w", ErrRegistryNotFound, c.registryURL, err)
	}

	// Parse JSON
	var registry Registry
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidRegistry, err)
	}

	return &registry, nil
}

// GetComponent retrieves a specific component from the registry
func (r *Registry) GetComponent(name string) (Component, error) {
	component, exists := r.Components[name]
	if !exists {
		return Component{}, fmt.Errorf("%w (name=%q)", ErrComponentNotFound, name)
	}
	return component, nil
}

// ListComponents returns a list of all component names
func (r *Registry) ListComponents() []string {
	var names []string
	for name := range r.Components {
		names = append(names, name)
	}
	return names
}

// Validate validates the registry structure
func (r *Registry) Validate() error {
	if r.Components == nil {
		return fmt.Errorf("%w: components field is required", ErrInvalidRegistry)
	}

	for name, component := range r.Components {
		if len(component.Files) == 0 {
			return fmt.Errorf("%w: component %q has no files", ErrInvalidRegistry, name)
		}

		for i, file := range component.Files {
			if file.Kind == "" {
				return fmt.Errorf("%w: component %q file %d is missing kind", ErrInvalidRegistry, name, i)
			}
			if file.Source == "" {
				return fmt.Errorf("%w: component %q file %d is missing source", ErrInvalidRegistry, name, i)
			}
			if file.Target == "" {
				return fmt.Errorf("%w: component %q file %d is missing target", ErrInvalidRegistry, name, i)
			}
			if file.Kind != "file" && file.Kind != "folder" {
				return fmt.Errorf("%w: component %q file %d has invalid kind %q", ErrInvalidRegistry, name, i, file.Kind)
			}
		}
	}

	// Validate dependencies
	if err := r.ValidateDependencies(); err != nil {
		return err
	}

	return nil
}

// ResolveDependencies resolves component dependencies and returns them in installation order
func (r *Registry) ResolveDependencies(componentNames []string) ([]string, error) {
	// Validate all requested components exist
	for _, name := range componentNames {
		if _, exists := r.Components[name]; !exists {
			return nil, fmt.Errorf("%w (name=%q)", ErrComponentNotFound, name)
		}
	}

	// Collect all dependencies recursively
	allDeps := make(map[string]bool)
	if err := r.collectDependencies(componentNames, allDeps, make(map[string]bool)); err != nil {
		return nil, err
	}

	// Convert to slice for topological sort
	var components []string
	for name := range allDeps {
		components = append(components, name)
	}

	// Perform topological sort to get correct installation order
	sorted, err := r.topologicalSort(components)
	if err != nil {
		return nil, err
	}

	return sorted, nil
}

// collectDependencies recursively collects all dependencies for given components
func (r *Registry) collectDependencies(componentNames []string, collected map[string]bool, visiting map[string]bool) error {
	for _, name := range componentNames {
		if err := r.collectDependency(name, collected, visiting); err != nil {
			return err
		}
	}
	return nil
}

// collectDependency recursively collects dependencies for a single component
func (r *Registry) collectDependency(name string, collected map[string]bool, visiting map[string]bool) error {
	// Check for circular dependency
	if visiting[name] {
		return fmt.Errorf("%w: component %q", ErrCircularDependency, name)
	}

	// Already processed
	if collected[name] {
		return nil
	}

	// Check if component exists
	component, exists := r.Components[name]
	if !exists {
		return fmt.Errorf("%w (name=%q)", ErrComponentNotFound, name)
	}

	// Mark as visiting (for circular dependency detection)
	visiting[name] = true

	// Recursively collect dependencies
	for _, dep := range component.Requires {
		if err := r.collectDependency(dep, collected, visiting); err != nil {
			return err
		}
	}

	// Mark as collected and remove from visiting
	collected[name] = true
	delete(visiting, name)

	return nil
}

// topologicalSort sorts components based on their dependencies
func (r *Registry) topologicalSort(componentNames []string) ([]string, error) {
	// Create adjacency list and in-degree count
	adjList := make(map[string][]string)
	inDegree := make(map[string]int)

	// Initialize
	for _, name := range componentNames {
		adjList[name] = []string{}
		inDegree[name] = 0
	}

	// Build graph
	for _, name := range componentNames {
		component := r.Components[name]
		for _, dep := range component.Requires {
			// Only add edges for components in our list
			if _, exists := inDegree[dep]; exists {
				adjList[dep] = append(adjList[dep], name)
				inDegree[name]++
			}
		}
	}

	// Kahn's algorithm for topological sorting
	var queue []string
	var result []string

	// Find all nodes with no incoming edges
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	// Process queue
	for len(queue) > 0 {
		// Remove node from queue
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Remove edges from current node
		for _, neighbor := range adjList[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// Check for circular dependencies
	if len(result) != len(componentNames) {
		return nil, fmt.Errorf("%w: unable to resolve dependencies", ErrCircularDependency)
	}

	return result, nil
}

// ValidateDependencies validates that all component dependencies exist and there are no circular dependencies
func (r *Registry) ValidateDependencies() error {
	for name, component := range r.Components {
		// Check that all dependencies exist
		for _, dep := range component.Requires {
			if _, exists := r.Components[dep]; !exists {
				return fmt.Errorf("%w: component %q requires %q", ErrMissingDependency, name, dep)
			}
		}
	}

	// Check for circular dependencies by trying to resolve all components
	var allComponents []string
	for name := range r.Components {
		allComponents = append(allComponents, name)
	}

	_, err := r.ResolveDependencies(allComponents)
	return err
}
