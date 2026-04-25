// Package config provides configuration management for WinStatGo.
// It supports INI format configuration files with automatic saving.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/ini.v1"
)

// Config holds all application configuration.
type Config struct {
	filePath string
	mu       sync.RWMutex

	// General settings
	General GeneralConfig

	// Display settings
	Display DisplayConfig

	// Network settings
	Network NetworkConfig

	// Appearance settings
	Appearance AppearanceConfig

	// Plugin settings
	Plugin PluginConfig
}

// GeneralConfig holds general application settings.
type GeneralConfig struct {
	Language    string
	AutoStart   bool
	CheckUpdate bool
	StartMinimized bool
}

// DisplayConfig holds display settings.
type DisplayConfig struct {
	ShowCPU        bool
	ShowMemory     bool
	ShowNetwork    bool
	ShowTemperature bool
	ShowGPU        bool
}

// NetworkConfig holds network monitoring settings.
type NetworkConfig struct {
	Adapter       string
	UpdateInterval int
}

// AppearanceConfig holds appearance settings.
type AppearanceConfig struct {
	Skin            string
	Opacity         int
	AlwaysOnTop     bool
	MousePenetrate  bool
	LockPosition    bool
	WindowX         int
	WindowY         int
}

// PluginConfig holds plugin settings.
type PluginConfig struct {
	EnablePlugins bool
	PluginDir     string
}

// Default returns the default configuration.
func Default() *Config {
	return &Config{
		General: GeneralConfig{
			Language:    "en_US",
			AutoStart:   false,
			CheckUpdate: true,
			StartMinimized: false,
		},
		Display: DisplayConfig{
			ShowCPU:        true,
			ShowMemory:     true,
			ShowNetwork:    true,
			ShowTemperature: true,
			ShowGPU:        true,
		},
		Network: NetworkConfig{
			Adapter:       "auto",
			UpdateInterval: 1000,
		},
		Appearance: AppearanceConfig{
			Skin:           "default",
			Opacity:        255,
			AlwaysOnTop:    true,
			MousePenetrate: false,
			LockPosition:   false,
			WindowX:        -1,
			WindowY:        -1,
		},
		Plugin: PluginConfig{
			EnablePlugins: true,
			PluginDir:     "plugins",
		},
	}
}

// Load loads configuration from a file.
// If the file doesn't exist, returns default configuration.
func Load(filePath string) (*Config, error) {
	cfg := Default()
	cfg.filePath = filePath

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return cfg, nil
	}

	// Load INI file
	file, err := ini.Load(filePath)
	if err != nil {
		return cfg, err
	}

	// Parse general settings
	if sec := file.Section("General"); sec != nil {
		cfg.General.Language = sec.Key("Language").MustString(cfg.General.Language)
		cfg.General.AutoStart = sec.Key("AutoStart").MustBool(cfg.General.AutoStart)
		cfg.General.CheckUpdate = sec.Key("CheckUpdate").MustBool(cfg.General.CheckUpdate)
		cfg.General.StartMinimized = sec.Key("StartMinimized").MustBool(cfg.General.StartMinimized)
	}

	// Parse display settings
	if sec := file.Section("Display"); sec != nil {
		cfg.Display.ShowCPU = sec.Key("ShowCPU").MustBool(cfg.Display.ShowCPU)
		cfg.Display.ShowMemory = sec.Key("ShowMemory").MustBool(cfg.Display.ShowMemory)
		cfg.Display.ShowNetwork = sec.Key("ShowNetwork").MustBool(cfg.Display.ShowNetwork)
		cfg.Display.ShowTemperature = sec.Key("ShowTemperature").MustBool(cfg.Display.ShowTemperature)
		cfg.Display.ShowGPU = sec.Key("ShowGPU").MustBool(cfg.Display.ShowGPU)
	}

	// Parse network settings
	if sec := file.Section("Network"); sec != nil {
		cfg.Network.Adapter = sec.Key("Adapter").MustString(cfg.Network.Adapter)
		cfg.Network.UpdateInterval = sec.Key("UpdateInterval").MustInt(cfg.Network.UpdateInterval)
	}

	// Parse appearance settings
	if sec := file.Section("Appearance"); sec != nil {
		cfg.Appearance.Skin = sec.Key("Skin").MustString(cfg.Appearance.Skin)
		cfg.Appearance.Opacity = sec.Key("Opacity").MustInt(cfg.Appearance.Opacity)
		cfg.Appearance.AlwaysOnTop = sec.Key("AlwaysOnTop").MustBool(cfg.Appearance.AlwaysOnTop)
		cfg.Appearance.MousePenetrate = sec.Key("MousePenetrate").MustBool(cfg.Appearance.MousePenetrate)
		cfg.Appearance.LockPosition = sec.Key("LockPosition").MustBool(cfg.Appearance.LockPosition)
		cfg.Appearance.WindowX = sec.Key("WindowX").MustInt(cfg.Appearance.WindowX)
		cfg.Appearance.WindowY = sec.Key("WindowY").MustInt(cfg.Appearance.WindowY)
	}

	// Parse plugin settings
	if sec := file.Section("Plugin"); sec != nil {
		cfg.Plugin.EnablePlugins = sec.Key("EnablePlugins").MustBool(cfg.Plugin.EnablePlugins)
		cfg.Plugin.PluginDir = sec.Key("PluginDir").MustString(cfg.Plugin.PluginDir)
	}

	return cfg, nil
}

// Save saves the configuration to file.
func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Ensure directory exists
	dir := filepath.Dir(c.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file := ini.Empty()

	// General section
	sec := file.Section("General")
	sec.Key("Language").SetValue(c.General.Language)
	sec.Key("AutoStart").SetValue(boolToStr(c.General.AutoStart))
	sec.Key("CheckUpdate").SetValue(boolToStr(c.General.CheckUpdate))
	sec.Key("StartMinimized").SetValue(boolToStr(c.General.StartMinimized))

	// Display section
	sec = file.Section("Display")
	sec.Key("ShowCPU").SetValue(boolToStr(c.Display.ShowCPU))
	sec.Key("ShowMemory").SetValue(boolToStr(c.Display.ShowMemory))
	sec.Key("ShowNetwork").SetValue(boolToStr(c.Display.ShowNetwork))
	sec.Key("ShowTemperature").SetValue(boolToStr(c.Display.ShowTemperature))
	sec.Key("ShowGPU").SetValue(boolToStr(c.Display.ShowGPU))

	// Network section
	sec = file.Section("Network")
	sec.Key("Adapter").SetValue(c.Network.Adapter)
	sec.Key("UpdateInterval").SetValue(intToStr(c.Network.UpdateInterval))

	// Appearance section
	sec = file.Section("Appearance")
	sec.Key("Skin").SetValue(c.Appearance.Skin)
	sec.Key("Opacity").SetValue(intToStr(c.Appearance.Opacity))
	sec.Key("AlwaysOnTop").SetValue(boolToStr(c.Appearance.AlwaysOnTop))
	sec.Key("MousePenetrate").SetValue(boolToStr(c.Appearance.MousePenetrate))
	sec.Key("LockPosition").SetValue(boolToStr(c.Appearance.LockPosition))
	sec.Key("WindowX").SetValue(intToStr(c.Appearance.WindowX))
	sec.Key("WindowY").SetValue(intToStr(c.Appearance.WindowY))

	// Plugin section
	sec = file.Section("Plugin")
	sec.Key("EnablePlugins").SetValue(boolToStr(c.Plugin.EnablePlugins))
	sec.Key("PluginDir").SetValue(c.Plugin.PluginDir)

	return file.SaveTo(c.filePath)
}

// GetFilePath returns the configuration file path.
func (c *Config) GetFilePath() string {
	return c.filePath
}

// Helper functions
func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func intToStr(i int) string {
	return fmt.Sprintf("%d", i)
}
