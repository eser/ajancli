package cmd

import (
	"fmt"
	"strings"

	"github.com/eser/ajancli/pkg/config"
	"github.com/eser/ajancli/pkg/logger"
	"github.com/eser/ajancli/pkg/registry"
	"github.com/spf13/cobra"
)

var (
	addOverwrite bool
	addAll       bool
	addPath      string
	addYes       bool
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [components...]",
	Short: "Add components to your project",
	Long: `Add one or more components to your project from the registry.

Examples:
  ajancli add connfx           # Add the connfx component
  ajancli add connfx logger    # Add multiple components
  ajancli add --all            # Add all available components
  ajancli add --path ./custom  # Add to a custom path`,
	RunE: runAdd,
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().BoolVarP(&addOverwrite, "overwrite", "o", false, "overwrite existing files")
	addCmd.Flags().BoolVarP(&addAll, "all", "a", false, "add all available components")
	addCmd.Flags().StringVarP(&addPath, "path", "p", "", "custom path to add components")
	addCmd.Flags().BoolVarP(&addYes, "yes", "y", false, "skip confirmation prompts")
}

func runAdd(cmd *cobra.Command, args []string) error {
	log := logger.Get()

	// Load project configuration
	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("failed to load project config. Run 'ajancli init' first: %w", err)
	}

	// Initialize registry client
	registryClient := registry.NewClient(cfg.Registry)

	// Fetch registry
	reg, err := registryClient.Fetch()
	if err != nil {
		return fmt.Errorf("failed to fetch registry: %w", err)
	}

	var components []string

	if addAll {
		// Add all components
		for name := range reg.Components {
			components = append(components, name)
		}
		log.Info(fmt.Sprintf("Adding all %d components...", len(components)))
	} else if len(args) == 0 {
		// Interactive selection
		selected, err := registry.SelectComponents(reg)
		if err != nil {
			return fmt.Errorf("failed to select components: %w", err)
		}
		components = selected
	} else {
		components = args
	}

	if len(components) == 0 {
		log.Info("No components selected")
		return nil
	}

	// Validate components exist
	var invalidComponents []string
	for _, name := range components {
		if _, exists := reg.Components[name]; !exists {
			invalidComponents = append(invalidComponents, name)
		}
	}

	if len(invalidComponents) > 0 {
		return fmt.Errorf("invalid components: %s", strings.Join(invalidComponents, ", "))
	}

	// Resolve dependencies
	installOrder, err := reg.ResolveDependencies(components)
	if err != nil {
		return fmt.Errorf("failed to resolve dependencies: %w", err)
	}

	// Show what will be installed (including dependencies)
	if len(installOrder) > len(components) {
		log.Info("The following components will be installed (including dependencies):")
		for _, name := range installOrder {
			isDependency := true
			for _, original := range components {
				if original == name {
					isDependency = false
					break
				}
			}
			if isDependency {
				log.Info(fmt.Sprintf("  - %s (dependency)", name))
			} else {
				log.Info(fmt.Sprintf("  - %s", name))
			}
		}
	}

	// Confirm installation
	if !addYes {
		confirmed, err := registry.ConfirmInstallation(installOrder)
		if err != nil {
			return fmt.Errorf("failed to get confirmation: %w", err)
		}
		if !confirmed {
			log.Info("Installation cancelled")
			return nil
		}
	}

	// Install components with dependencies
	installer := registry.NewInstaller(cfg, addOverwrite)

	err = installer.InstallWithDependencies(reg, components, addPath)
	if err != nil {
		return fmt.Errorf("failed to install components: %w", err)
	}

	log.Info(fmt.Sprintf("Successfully installed %d component(s) with dependencies", len(installOrder)))
	return nil
}
