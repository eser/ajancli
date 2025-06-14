package registry_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/eser/ajancli/pkg/registry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Fetch_HTTP(t *testing.T) {
	t.Run("successful HTTP fetch", func(t *testing.T) {
		t.Parallel()

		// Create test registry
		testRegistry := registry.Registry{
			Components: map[string]registry.Component{
				"test-component": {
					Files: []registry.ComponentFile{
						{
							Kind:     "file",
							Provider: "github",
							Source:   "github.com/example/repo/tree/main/file.go",
							Target:   "pkg/file.go",
						},
					},
				},
			},
		}

		// Create test server
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(testRegistry)
		}))
		defer server.Close()

		// Create client and fetch
		client := registry.NewClient(server.URL)
		result, err := client.Fetch()

		require.NoError(t, err)
		assert.Equal(t, testRegistry.Components, result.Components)
	})

	t.Run("HTTP 404 error", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		client := registry.NewClient(server.URL)
		_, err := client.Fetch()

		assert.Error(t, err)
		assert.ErrorIs(t, err, registry.ErrRegistryNotFound)
		assert.Contains(t, err.Error(), "status=404")
	})

	t.Run("invalid JSON response", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("invalid json"))
		}))
		defer server.Close()

		client := registry.NewClient(server.URL)
		_, err := client.Fetch()

		assert.Error(t, err)
		assert.ErrorIs(t, err, registry.ErrInvalidRegistry)
	})
}

func TestClient_Fetch_File(t *testing.T) {
	t.Run("successful file fetch with absolute path", func(t *testing.T) {
		t.Parallel()

		// Create test registry
		testRegistry := registry.Registry{
			Components: map[string]registry.Component{
				"test-component": {
					Files: []registry.ComponentFile{
						{
							Kind:     "file",
							Provider: "github",
							Source:   "github.com/example/repo/tree/main/file.go",
							Target:   "pkg/file.go",
						},
					},
				},
			},
		}

		// Create temporary file
		tempDir := t.TempDir()
		registryFile := filepath.Join(tempDir, "registry.json")

		data, err := json.MarshalIndent(testRegistry, "", "  ")
		require.NoError(t, err)

		err = os.WriteFile(registryFile, data, 0644)
		require.NoError(t, err)

		// Test with file:// URL
		fileURL := "file://" + registryFile
		client := registry.NewClient(fileURL)
		result, err := client.Fetch()

		require.NoError(t, err)
		assert.Equal(t, testRegistry.Components, result.Components)
	})

	t.Run("successful file fetch with relative path", func(t *testing.T) {
		// Create test registry
		testRegistry := registry.Registry{
			Components: map[string]registry.Component{
				"test-component": {
					Files: []registry.ComponentFile{
						{
							Kind:     "file",
							Provider: "github",
							Source:   "github.com/example/repo/tree/main/file.go",
							Target:   "pkg/file.go",
						},
					},
				},
			},
		}

		// Create temporary file in current directory
		registryFile := "test_registry.json"
		defer os.Remove(registryFile) // Cleanup

		data, err := json.MarshalIndent(testRegistry, "", "  ")
		require.NoError(t, err)

		err = os.WriteFile(registryFile, data, 0644)
		require.NoError(t, err)

		// Test with relative file:// URL
		fileURL := "file:./" + registryFile
		client := registry.NewClient(fileURL)
		result, err := client.Fetch()

		require.NoError(t, err)
		assert.Equal(t, testRegistry.Components, result.Components)
	})

	t.Run("file not found", func(t *testing.T) {
		t.Parallel()

		client := registry.NewClient("file:./nonexistent.json")
		_, err := client.Fetch()

		assert.Error(t, err)
		assert.ErrorIs(t, err, registry.ErrRegistryNotFound)
		assert.Contains(t, err.Error(), "file not found")
	})

	t.Run("invalid JSON in file", func(t *testing.T) {
		t.Parallel()

		// Create temporary file with invalid JSON
		tempDir := t.TempDir()
		registryFile := filepath.Join(tempDir, "invalid.json")

		err := os.WriteFile(registryFile, []byte("invalid json"), 0644)
		require.NoError(t, err)

		fileURL := "file://" + registryFile
		client := registry.NewClient(fileURL)
		_, err = client.Fetch()

		assert.Error(t, err)
		assert.ErrorIs(t, err, registry.ErrInvalidRegistry)
	})

	t.Run("invalid file URL", func(t *testing.T) {
		t.Parallel()

		client := registry.NewClient("file://[invalid-url")
		_, err := client.Fetch()

		assert.Error(t, err)
		assert.ErrorIs(t, err, registry.ErrRegistryNotFound)
		assert.Contains(t, err.Error(), "failed to parse file URL")
	})
}

func TestRegistry_GetComponent(t *testing.T) {
	tests := []struct {
		name          string
		registry      registry.Registry
		componentName string
		expectedErr   error
		shouldFind    bool
	}{
		{
			name: "component found",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{Kind: "file", Provider: "github", Source: "test", Target: "test"},
						},
					},
				},
			},
			componentName: "test",
			shouldFind:    true,
		},
		{
			name: "component not found",
			registry: registry.Registry{
				Components: map[string]registry.Component{},
			},
			componentName: "nonexistent",
			expectedErr:   registry.ErrComponentNotFound,
			shouldFind:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			component, err := tt.registry.GetComponent(tt.componentName)

			if tt.shouldFind {
				assert.NoError(t, err)
				assert.NotEmpty(t, component.Files)
			} else {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
			}
		})
	}
}

func TestRegistry_ListComponents(t *testing.T) {
	t.Run("list components", func(t *testing.T) {
		t.Parallel()

		registry := registry.Registry{
			Components: map[string]registry.Component{
				"component1": {Files: []registry.ComponentFile{{Kind: "file", Provider: "github", Source: "test", Target: "test"}}},
				"component2": {Files: []registry.ComponentFile{{Kind: "file", Provider: "github", Source: "test", Target: "test"}}},
			},
		}

		names := registry.ListComponents()
		assert.Len(t, names, 2)
		assert.Contains(t, names, "component1")
		assert.Contains(t, names, "component2")
	})

	t.Run("empty registry", func(t *testing.T) {
		t.Parallel()

		registry := registry.Registry{
			Components: map[string]registry.Component{},
		}

		names := registry.ListComponents()
		assert.Empty(t, names)
	})
}

func TestRegistry_Validate(t *testing.T) {
	tests := []struct {
		name        string
		registry    registry.Registry
		expectedErr error
		shouldPass  bool
	}{
		{
			name: "valid registry",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{
								Kind:     "file",
								Provider: "github",
								Source:   "github.com/example/repo/tree/main/file.go",
								Target:   "pkg/file.go",
							},
						},
					},
				},
			},
			shouldPass: true,
		},
		{
			name: "nil components",
			registry: registry.Registry{
				Components: nil,
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
		{
			name: "component with no files",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {Files: []registry.ComponentFile{}},
				},
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
		{
			name: "file missing kind",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{Provider: "github", Source: "test", Target: "test"},
						},
					},
				},
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
		{
			name: "file missing source",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{Kind: "file", Provider: "github", Target: "test"},
						},
					},
				},
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
		{
			name: "file missing target",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{Kind: "file", Provider: "github", Source: "test"},
						},
					},
				},
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
		{
			name: "invalid file kind",
			registry: registry.Registry{
				Components: map[string]registry.Component{
					"test": {
						Files: []registry.ComponentFile{
							{Kind: "invalid", Provider: "github", Source: "test", Target: "test"},
						},
					},
				},
			},
			expectedErr: registry.ErrInvalidRegistry,
			shouldPass:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.registry.Validate()

			if tt.shouldPass {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tt.expectedErr)
			}
		})
	}
}
