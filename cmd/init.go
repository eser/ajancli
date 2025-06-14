package cmd

import (
	"fmt"

	"github.com/eser/ajancli/pkg/config"
	"github.com/eser/ajancli/pkg/logger"
	"github.com/eser/ajancli/pkg/project"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	initForce bool
	initPath  string
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new ajancli project configuration",
	Long: `Initialize a new ajancli project by creating a configuration file
and setting up the necessary directory structure for components.

This command will:
- Create an ajancli.json configuration file
- Set up the pkg directory structure
- Configure default registry settings`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().BoolVarP(&initForce, "force", "f", false, "force initialization even if config exists")
	initCmd.Flags().StringVarP(&initPath, "path", "p", ".", "path to initialize the project")
}

func runInit(cmd *cobra.Command, args []string) error {
	log := logger.Get()

	log.Info("Initializing ajancli project...")

	projectPath := initPath
	if projectPath == "" {
		projectPath = "."
	}

	// Check if project already exists
	if !initForce {
		exists, err := config.ProjectExists(projectPath)
		if err != nil {
			return fmt.Errorf("failed to check project existence: %w", err)
		}
		if exists {
			return fmt.Errorf("ajancli project already exists in %s. Use --force to overwrite", projectPath)
		}
	}

	// Initialize project
	proj, err := project.Initialize(projectPath, viper.GetString("registry"))
	if err != nil {
		return fmt.Errorf("failed to initialize project: %w", err)
	}

	log.Info("Project initialized successfully!")
	log.Info(fmt.Sprintf("Configuration saved to: %s", proj.ConfigPath))
	log.Info(fmt.Sprintf("Components directory: %s", proj.ComponentsDir))

	return nil
}
