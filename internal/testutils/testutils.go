package testutils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"

	"github.com/bombfork/gg-runners/internal/config"
)

func InitTestconfig(t *testing.T, configContent string) error {
	// Create a temporary directory for the config file
	tempDir := t.TempDir()

	// Create the config file path
	configFilePath := filepath.Join(tempDir, "config.yaml")

	// Write the config content to the temp file
	if err := os.WriteFile(configFilePath, []byte(configContent), 0644); err != nil {
		return err
	}

	// Set the config path to the temp dir
	viper.AddConfigPath(tempDir)

	// Initialize the config
	if err := config.Init(); err != nil {
		return err
	}

	return nil
}
