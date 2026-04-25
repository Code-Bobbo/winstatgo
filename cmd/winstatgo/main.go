// WinStatGo - A lightweight Windows system monitoring tool
// Main entry point
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/code-bobbo/winstatgo/internal/config"
	"github.com/code-bobbo/winstatgo/internal/ui"
)

var (
	// Version is the application version
	Version = "1.0.0"

	// GitCommit is the git commit hash
	GitCommit = "unknown"

	// BuildDate is the build date
	BuildDate = "unknown"
)

func main() {
	// Print version info
	fmt.Printf("WinStatGo v%s (commit: %s, built: %s)\n", Version, GitCommit, BuildDate)

	// Get config path
	configPath, configDir := getConfigPath()
	fmt.Printf("Config directory: %s\n", configDir)

	// Ensure config directory exists
	os.MkdirAll(configDir, 0755)

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
		cfg = config.Default()
		cfg.Save()
	}

	// Create application
	app, err := ui.NewApp(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create application: %v\n", err)
		os.Exit(1)
	}

	// Run application
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// getConfigPath returns the path to the configuration file and the config directory.
func getConfigPath() (string, string) {
	// Try to use the same directory as the executable first
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		configPath := filepath.Join(exeDir, "config.ini")
		// Check if config exists there
		if _, err := os.Stat(configPath); err == nil {
			return configPath, exeDir
		}
	}

	// Fall back to AppData
	appData, err := os.UserConfigDir()
	if err != nil {
		appData = "."
	}

	configDir := filepath.Join(appData, "WinStatGo")
	return filepath.Join(configDir, "config.ini"), configDir
}
