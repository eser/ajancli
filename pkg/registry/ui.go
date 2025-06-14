package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/eser/ajancli/pkg/config"
	"github.com/fatih/color"
)

var (
	colorGreen  = color.New(color.FgGreen).SprintFunc()
	colorYellow = color.New(color.FgYellow).SprintFunc()
	colorRed    = color.New(color.FgRed).SprintFunc()
	colorBlue   = color.New(color.FgBlue).SprintFunc()
)

// SelectComponents presents an interactive selection of components
func SelectComponents(registry *Registry) ([]string, error) {
	if len(registry.Components) == 0 {
		return nil, fmt.Errorf("no components available in registry")
	}

	// Create sorted list of component names with descriptions
	var options []string
	componentNames := make([]string, 0, len(registry.Components))

	for name := range registry.Components {
		componentNames = append(componentNames, name)
	}
	sort.Strings(componentNames)

	for _, name := range componentNames {
		component := registry.Components[name]
		description := fmt.Sprintf("%s (%d file(s))", name, len(component.Files))
		if len(component.Files) > 0 {
			description += fmt.Sprintf(" - %s", component.Files[0].Kind)
		}
		options = append(options, description)
	}

	// Create multiselect prompt
	var selected []int
	prompt := &survey.MultiSelect{
		Message: "Select components to install:",
		Options: options,
		Help:    "Use space to select/deselect, enter to confirm",
	}

	err := survey.AskOne(prompt, &selected)
	if err != nil {
		return nil, fmt.Errorf("failed to get component selection: %w", err)
	}

	// Convert indices back to component names
	var selectedNames []string
	for _, idx := range selected {
		selectedNames = append(selectedNames, componentNames[idx])
	}

	return selectedNames, nil
}

// ConfirmInstallation asks for confirmation before installing components
func ConfirmInstallation(components []string) (bool, error) {
	if len(components) == 0 {
		return false, nil
	}

	message := fmt.Sprintf("Install %s component(s)?", colorBlue(fmt.Sprintf("%d", len(components))))
	if len(components) <= 5 {
		message = fmt.Sprintf("Install these components?\n%s",
			colorGreen("  • "+strings.Join(components, "\n  • ")))
	}

	var confirmed bool
	prompt := &survey.Confirm{
		Message: message,
		Default: true,
	}

	err := survey.AskOne(prompt, &confirmed)
	if err != nil {
		return false, fmt.Errorf("failed to get confirmation: %w", err)
	}

	return confirmed, nil
}

// ConfirmRemoval asks for confirmation before removing components
func ConfirmRemoval(components []string) (bool, error) {
	if len(components) == 0 {
		return false, nil
	}

	message := fmt.Sprintf("%s This will permanently delete:\n%s",
		colorRed("⚠ WARNING:"),
		colorYellow("  • "+strings.Join(components, "\n  • ")))

	var confirmed bool
	prompt := &survey.Confirm{
		Message: message,
		Default: false,
	}

	err := survey.AskOne(prompt, &confirmed)
	if err != nil {
		return false, fmt.Errorf("failed to get confirmation: %w", err)
	}

	return confirmed, nil
}

// GetInstalledComponents returns a list of installed component names
func GetInstalledComponents(cfg *config.Config) ([]string, error) {
	if cfg.Installed == nil {
		return []string{}, nil
	}
	return cfg.Installed, nil
}

// OutputJSON outputs components in JSON format
func OutputJSON(components map[string]Component) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(components)
}

// FormatComponentInfo formats component information for display
func FormatComponentInfo(name string, component Component) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("%s %s\n", colorBlue("Component:"), colorGreen(name)))
	builder.WriteString(fmt.Sprintf("%s %d\n", colorBlue("Files:"), len(component.Files)))

	for i, file := range component.Files {
		prefix := "├─"
		if i == len(component.Files)-1 {
			prefix = "└─"
		}

		builder.WriteString(fmt.Sprintf("  %s %s %s → %s\n",
			prefix,
			colorYellow(file.Kind),
			file.Source,
			colorGreen(file.Target)))
	}

	return builder.String()
}

// ShowInstallationSummary displays a summary of the installation
func ShowInstallationSummary(installed []string) {
	if len(installed) == 0 {
		return
	}

	fmt.Printf("\n%s Successfully installed %d component(s):\n",
		colorGreen("✓"), len(installed))

	for _, name := range installed {
		fmt.Printf("  %s %s\n", colorGreen("•"), name)
	}

	fmt.Printf("\n%s Components are now available in your pkg directory.\n",
		colorBlue("ℹ"))
}

// ShowRemovalSummary displays a summary of the removal
func ShowRemovalSummary(removed []string) {
	if len(removed) == 0 {
		return
	}

	fmt.Printf("\n%s Successfully removed %d component(s):\n",
		colorGreen("✓"), len(removed))

	for _, name := range removed {
		fmt.Printf("  %s %s\n", colorRed("•"), name)
	}
}
