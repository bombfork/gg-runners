package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestInit(t *testing.T) {
	// Create a temporary directory for the config file
	tempDir, err := os.MkdirTemp("", "config_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir) // Clean up the temp directory

	// Create the config file path
	configFilePath := filepath.Join(tempDir, "config.yaml")

	// Set up a temporary config file for testing
	configContent := `
github:
  owner: test_owner
`

	// Write the config content to the temp file
	if err := os.WriteFile(configFilePath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write to temp config file: %v", err)
	}

	// Set the config path to the temp dir
	viper.AddConfigPath(tempDir)

	// Initialize the config
	if err := Init(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Check if the token is set correctly
	owner := GetString("github.owner")
	if owner != "test_owner" {
		t.Errorf("Expected token to be 'test_owner', got '%s'", owner)
	}
}

func TestGet(t *testing.T) {
	viper.Set("test.key", "test_value")
	result := Get("test.key").(string)
	if result != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", result)
	}
}

func TestGetString(t *testing.T) {
	viper.Set("test.key", "test_value")
	result := GetString("test.key")
	if result != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", result)
	}
}

func TestGetInt(t *testing.T) {
	viper.Set("test.int_key", 42)
	result := GetInt("test.int_key")
	if result != 42 {
		t.Errorf("Expected 42, got %d", result)
	}
}

func TestGetBool(t *testing.T) {
	viper.Set("test.bool_key", true)
	result := GetBool("test.bool_key")
	if result != true {
		t.Errorf("Expected true, got %v", result)
	}
}

func TestGetStringSlice(t *testing.T) {
	viper.Set("test.slice_key", []string{"value1", "value2"})
	result := GetStringSlice("test.slice_key")
	expected := []string{"value1", "value2"}
	if len(result) != len(expected) {
		t.Errorf("Expected slice length %d, got %d", len(expected), len(result))
	}
	for i, v := range expected {
		if result[i] != v {
			t.Errorf("Expected '%s', got '%s'", v, result[i])
		}
	}
}
