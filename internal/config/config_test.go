package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.TimeWindowDays != 7 {
		t.Errorf("Expected TimeWindowDays=7, got %d", cfg.TimeWindowDays)
	}
	if cfg.OutputFormat != "both" {
		t.Errorf("Expected OutputFormat=both, got %s", cfg.OutputFormat)
	}
	if len(cfg.DateFormats) == 0 {
		t.Error("DateFormats should not be empty")
	}
}

func TestConfigValidate(t *testing.T) {
	cfg := DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Errorf("DefaultConfig should be valid: %v", err)
	}

	cfg.OutputFormat = "invalid"
	if err := cfg.Validate(); err == nil {
		t.Error("Expected error for invalid output format")
	}

	cfg.OutputFormat = "both"
	cfg.TimeWindowDays = -1
	if err := cfg.Validate(); err == nil {
		t.Error("Expected error for negative time window")
	}
}

func TestLoadConfig(t *testing.T) {
	// Test loading non-existent file
	_, err := LoadConfig("nonexistent.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}

	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `
time_window_days: 14
output_format: ascii
output_dir: ./test_output/
date_formats:
  - "2006-01-02"
  - "2006/01/02"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Errorf("Failed to load config: %v", err)
	}
	if cfg.TimeWindowDays != 14 {
		t.Errorf("Expected TimeWindowDays=14, got %d", cfg.TimeWindowDays)
	}
	if cfg.OutputFormat != "ascii" {
		t.Errorf("Expected OutputFormat=ascii, got %s", cfg.OutputFormat)
	}
}

func TestConfigTimeWindow(t *testing.T) {
	cfg := DefaultConfig()
	tw := cfg.TimeWindow()
	if tw.Hours() != 24*7 {
		t.Errorf("Expected 7 days in hours, got %v", tw.Hours())
	}
}
