package gh

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"

	"github.com/bombfork/gg-runners/internal/config"
)

// MockRunner is a mock implementation of the Runner interface for testing
type MockRunner struct {
	shouldFail bool
}

func (m *MockRunner) Create(pool *Pool, owner, repo, token string) error {
	if m.shouldFail {
		return errors.New("failed to create runner")
	}
	return nil
}

func TestScaleUp_Success(t *testing.T) {
	runner := &MockRunner{}
	pool := &Pool{
		Name:       "test-pool",
		RunnerType: runner,
		Current:    0,
		Max:        2,
	}

	err := pool.ScaleUp("owner", "repo", "token")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if pool.Current != 1 {
		t.Errorf("Expected Current to be 1, got %d", pool.Current)
	}
}

func TestScaleUp_MaxCapacity(t *testing.T) {
	runner := &MockRunner{}
	pool := &Pool{
		Name:       "test-pool",
		RunnerType: runner,
		Current:    2,
		Max:        2,
	}

	err := pool.ScaleUp("owner", "repo", "token")
	if err == nil {
		t.Fatal("Expected an error, got none")
	}
	if pool.Current != 2 {
		t.Errorf("Expected Current to remain 2, got %d", pool.Current)
	}
}

func TestScaleUp_CreateFailure(t *testing.T) {
	runner := &MockRunner{shouldFail: true}
	pool := &Pool{
		Name:       "test-pool",
		RunnerType: runner,
		Current:    0,
		Max:        2,
	}

	err := pool.ScaleUp("owner", "repo", "token")
	if err == nil {
		t.Fatal("Expected an error, got none")
	}
	if pool.Current != 0 {
		t.Errorf("Expected Current to remain 0, got %d", pool.Current)
	}
}

func TestScaleDown_Success(t *testing.T) {
	runner := &MockRunner{}
	pool := &Pool{
		Name:       "test-pool",
		RunnerType: runner,
		Current:    1,
		Max:        2,
	}

	err := pool.ScaleDown()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if pool.Current != 0 {
		t.Errorf("Expected Current to be 0, got %d", pool.Current)
	}
}

func TestScaleDown_EmptyPool(t *testing.T) {
	runner := &MockRunner{}
	pool := &Pool{
		Name:       "test-pool",
		RunnerType: runner,
		Current:    0,
		Max:        2,
	}

	err := pool.ScaleDown()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if pool.Current != 0 {
		t.Errorf("Expected Current to remain 0, got %d", pool.Current)
	}
}

func TestPoolsFromConfig(t *testing.T) {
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
pools:
  - name: test-pool
    max: 2
    runner_type: mock_runner
`

	// Write the config content to the temp file
	if err := os.WriteFile(configFilePath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write to temp config file: %v", err)
	}

	// Set the config path to the temp dir
	viper.AddConfigPath(tempDir)

	// Initialize the config
	if err := config.Init(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	runners := map[string]*DockerRunner{
		"mock_runner": {},
	}

	pools := PoolsFromConfig(runners)
	if len(pools) != 1 {
		t.Fatalf("Expected 1 pool, got %d", len(pools))
	}
	if pools["test-pool"].Max != 2 {
		t.Errorf("Expected max to be 2, got %d", pools["test-pool"].Max)
	}
}

func TestPoolsFromConfigMissingRunnerType(t *testing.T) {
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
pools:
  - name: test-pool
    max: 2
    runner_type: missing_runner
`

	// Write the config content to the temp file
	if err := os.WriteFile(configFilePath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to write to temp config file: %v", err)
	}

	// Set the config path to the temp dir
	viper.AddConfigPath(tempDir)

	// Initialize the config
	if err := config.Init(); err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	runners := map[string]*DockerRunner{
		"mock_runner": {},
	}

	pools := PoolsFromConfig(runners)
	if len(pools) != 0 {
		t.Fatalf("Expected 0 pool, got %d", len(pools))
	}
}
