package testutils

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/bombfork/gg-runners/internal/config"
)

func InitTestconfig(t *testing.T, configContent string) {
	// Create a temporary directory for the config file
	tempDir := t.TempDir()

	// Create the config file path
	configFilePath := filepath.Join(tempDir, "config.yaml")

	// Write the config content to the temp file
	if err := os.WriteFile(configFilePath, []byte(configContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Set a dummy GITHUB_TOKEN
	if err := os.Setenv("GITHUB_TOKEN", "ghp_1234"); err != nil {
		t.Fatal(err)
	}

	// Initialize the config
	if err := config.Init(tempDir); err != nil {
		t.Fatal(err)
	}
}

func SilenceLogger() {
	log.SetOutput(io.Discard)
}
