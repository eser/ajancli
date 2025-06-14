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
	removeForce bool
	removeYes   bool
)

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove [components...]",
	Short: "Remove components from your project",
	Long: `Remove one or more components from your project.

Examples:
  ajancli remove connfx        # Remove the connfx component
  ajancli remove connfx logger # Remove multiple components
  ajancli remove --force       # Remove without confirmation`,
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().BoolVarP(&removeForce, "force", "f", false, "force removal without confirmation")
	removeCmd.Flags().BoolVarP(&removeYes, "yes", "y", false, "skip confirmation prompts")
}

func runRemove(cmd *cobra.Command, args []string) error {
	log := logger.Get()

	if len(args) == 0 {
		return fmt.Errorf("no components specified for removal")
	}

	// Load project configuration
	cfg, err := config.Load(".")
	if err != nil {
		return fmt.Errorf("failed to load project config. Run 'ajancli init' first: %w", err)
	}

	// Get installed components
	installed, err := registry.GetInstalledComponents(cfg)
	if err != nil {
		return fmt.Errorf("failed to get installed components: %w", err)
	}

	// Validate requested components are installed
	var notInstalled []string
	var toRemove []string

	for _, name := range args {
		found := false
		for _, installedName := range installed {
			if installedName == name {
				found = true
				toRemove = append(toRemove, name)
				break
			}
		}
		if !found {
			notInstalled = append(notInstalled, name)
		}
	}

	if len(notInstalled) > 0 {
		return fmt.Errorf("components not installed: %s", strings.Join(notInstalled, ", "))
	}

	if len(toRemove) == 0 {
		log.Info("No components to remove")
		return nil
	}

	// Confirm removal
	if !removeYes && !removeForce {
		confirmed, err := registry.ConfirmRemoval(toRemove)
		if err != nil {
			return fmt.Errorf("failed to get confirmation: %w", err)
		}
		if !confirmed {
			log.Info("Removal cancelled")
			return nil
		}
	}

	// Initialize registry client to get component definitions
	registryClient := registry.NewClient(cfg.Registry)
	reg, err := registryClient.Fetch()
	if err != nil {
		return fmt.Errorf("failed to fetch registry: %w", err)
	}

	// Remove components
	remover := registry.NewRemover(cfg)

	for _, name := range toRemove {
		log.Info(fmt.Sprintf("Removing component: %s", name))

		component, exists := reg.Components[name]
		if !exists {
			log.Warn(fmt.Sprintf("Component %s not found in registry, removing from local tracking only", name))
			continue
		}

		err := remover.Remove(name, component)
		if err != nil {
			return fmt.Errorf("failed to remove component %s: %w", name, err)
		}

		log.Info(fmt.Sprintf("✓ Removed: %s", name))
	}

	log.Info(fmt.Sprintf("Successfully removed %d component(s)", len(toRemove)))
	return nil
}
