package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.General.Language != "en_US" {
		t.Errorf("Expected default language 'en_US', got '%s'", cfg.General.Language)
	}
	if !cfg.Display.ShowCPU {
		t.Error("Expected ShowCPU to be true by default")
	}
	if cfg.Network.UpdateInterval != 1000 {
		t.Errorf("Expected default update interval 1000, got %d", cfg.Network.UpdateInterval)
	}
}

func TestLoadNonExistent(t *testing.T) {
	cfg, err := Load("/non/existent/path/config.ini")
	if err != nil {
		t.Errorf("Expected no error for non-existent file, got: %v", err)
	}
	if cfg == nil {
		t.Error("Expected non-nil config")
	}
}

func TestSaveAndLoad(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "winstatgo-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, "config.ini")

	// Create and save config
	cfg := Default()
	cfg.filePath = configPath
	cfg.General.Language = "zh_CN"
	cfg.General.AutoStart = true
	cfg.Display.ShowTemperature = false
	cfg.Appearance.Opacity = 200
	cfg.Network.UpdateInterval = 500

	if err := cfg.Save(); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	// Load and verify
	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if loaded.General.Language != "zh_CN" {
		t.Errorf("Expected language 'zh_CN', got '%s'", loaded.General.Language)
	}
	if !loaded.General.AutoStart {
		t.Error("Expected AutoStart to be true")
	}
	if loaded.Display.ShowTemperature {
		t.Error("Expected ShowTemperature to be false")
	}
	if loaded.Appearance.Opacity != 200 {
		t.Errorf("Expected opacity 200, got %d", loaded.Appearance.Opacity)
	}
	if loaded.Network.UpdateInterval != 500 {
		t.Errorf("Expected update interval 500, got %d", loaded.Network.UpdateInterval)
	}
}
