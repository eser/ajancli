package cmd

import (
	"fmt"
	"os"

	"github.com/eser/ajancli/pkg/logger"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile     string
	registryURL string
	verbose     bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "ajancli",
	Short: "A CLI tool for managing Go components and libraries",
	Long: `AjanCLI is a CLI tool that helps you add components and libraries to your Go projects.
It works similarly to shadcn/ui but for Go, using a centralized GitHub registry to fetch
and install components into your project's pkg directory.`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.ajancli.yaml)")
	rootCmd.PersistentFlags().StringVar(&registryURL, "registry", "https://raw.githubusercontent.com/eser/ajancli/main/registry.json", "registry URL")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	// Bind flags to viper
	viper.BindPFlag("registry", rootCmd.PersistentFlags().Lookup("registry"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".ajancli" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".ajancli")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
		}
	}

	// Initialize logger
	logger.Init(verbose)

	// Set default registry URL if not provided
	if !viper.IsSet("registry") {
		viper.Set("registry", "https://raw.githubusercontent.com/eser/ajancli/main/registry.json")
	}
}
