package cmd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/eser/ajancli/pkg/config"
	"github.com/eser/ajancli/pkg/logger"
	"github.com/eser/ajancli/pkg/registry"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	listInstalled bool
	listFormat    string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available or installed components",
	Long: `List components available in the registry or components already installed in your project.

Examples:
  ajancli list                # List all available components
  ajancli list --installed    # List only installed components
  ajancli list --format json  # Output in JSON format`,
	RunE: runList,
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVarP(&listInstalled, "installed", "i", false, "list only installed components")
	listCmd.Flags().StringVarP(&listFormat, "format", "f", "table", "output format (table, json)")
}

func runList(cmd *cobra.Command, args []string) error {
	log := logger.Get()

	var cfg *config.Config
	var err error

	// Only load config if checking installed components
	if listInstalled {
		cfg, err = config.Load(".")
		if err != nil {
			return fmt.Errorf("failed to load project config. Run 'ajancli init' first: %w", err)
		}
	} else {
		// Use default registry URL for listing available components
		cfg = &config.Config{Registry: viper.GetString("registry")}
	}

	// Initialize registry client
	registryClient := registry.NewClient(cfg.Registry)

	// Fetch registry
	reg, err := registryClient.Fetch()
	if err != nil {
		return fmt.Errorf("failed to fetch registry: %w", err)
	}

	var componentsToShow map[string]registry.Component

	if listInstalled {
		// Filter only installed components
		installed, err := registry.GetInstalledComponents(cfg)
		if err != nil {
			return fmt.Errorf("failed to get installed components: %w", err)
		}

		componentsToShow = make(map[string]registry.Component)
		for _, name := range installed {
			if component, exists := reg.Components[name]; exists {
				componentsToShow[name] = component
			}
		}

		if len(componentsToShow) == 0 {
			log.Info("No components installed yet. Run 'ajancli add <component>' to install components.")
			return nil
		}
	} else {
		componentsToShow = reg.Components
	}

	// Output based on format
	switch listFormat {
	case "json":
		return registry.OutputJSON(componentsToShow)
	case "table":
		return outputTable(componentsToShow, listInstalled)
	default:
		return fmt.Errorf("unsupported format: %s", listFormat)
	}
}

func outputTable(components map[string]registry.Component, installedOnly bool) error {
	if len(components) == 0 {
		return nil
	}

	// Sort component names
	var names []string
	for name := range components {
		names = append(names, name)
	}
	sort.Strings(names)

	// Create table writer
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	if installedOnly {
		fmt.Fprintln(w, "INSTALLED COMPONENT\tFILES\tTARGET")
	} else {
		fmt.Fprintln(w, "COMPONENT\tFILES\tDESCRIPTION")
	}

	fmt.Fprintln(w, "---\t---\t---")

	for _, name := range names {
		component := components[name]
		fileCount := len(component.Files)

		if installedOnly {
			// Show target paths for installed components
			var targets []string
			for _, file := range component.Files {
				targets = append(targets, file.Target)
			}
			target := ""
			if len(targets) > 0 {
				target = targets[0]
				if len(targets) > 1 {
					target += fmt.Sprintf(" (+%d more)", len(targets)-1)
				}
			}
			fmt.Fprintf(w, "%s\t%d\t%s\n", name, fileCount, target)
		} else {
			// Show description for available components
			description := fmt.Sprintf("%d file(s)", fileCount)
			if len(component.Files) > 0 {
				description += fmt.Sprintf(" - %s", component.Files[0].Kind)
				if len(component.Files) > 1 {
					description += fmt.Sprintf(" (+%d more)", len(component.Files)-1)
				}
			}
			fmt.Fprintf(w, "%s\t%d\t%s\n", name, fileCount, description)
		}
	}

	return w.Flush()
}
