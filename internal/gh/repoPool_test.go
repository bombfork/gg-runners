package gh

import (
	"errors"
	"testing"

	"github.com/bombfork/gg-runners/internal/testutils"
)

// MockRunner is a mock implementation of the Runner interface for testing
type MockRunner struct {
	shouldFail bool
}

func (m *MockRunner) CreateInRepo(pool *RepoPool) error {
	if m.shouldFail {
		return errors.New("failed to create runner")
	}
	return nil
}

func (m *MockRunner) CreateInOrg(pool *OrgPool) error {
	return errors.New("RepoPools shouldn't create Org Runners")
}

func TestScaleUp_Success(t *testing.T) {
	runner := &MockRunner{}
	pool := &RepoPool{
		Name:       "test-pool",
		Owner:      "test-owner",
		Repo:       "test-repo",
		RunnerType: runner,
		Current:    0,
		Max:        2,
		Min:        0,
	}

	err := pool.ScaleUp()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if pool.Current != 1 {
		t.Errorf("Expected Current to be 1, got %d", pool.Current)
	}
}

func TestScaleUp_MaxCapacity(t *testing.T) {
	runner := &MockRunner{}
	pool := &RepoPool{
		Name:       "test-pool",
		Owner:      "test-owner",
		Repo:       "test-repo",
		RunnerType: runner,
		Current:    2,
		Max:        2,
		Min:        0,
	}

	err := pool.ScaleUp()
	if err == nil {
		t.Fatal("Expected an error, got none")
	}
	if pool.Current != 2 {
		t.Errorf("Expected Current to remain 2, got %d", pool.Current)
	}
}

func TestScaleUp_CreateFailure(t *testing.T) {
	runner := &MockRunner{shouldFail: true}
	pool := &RepoPool{
		Name:       "test-pool",
		Owner:      "test-owner",
		Repo:       "test-repo",
		RunnerType: runner,
		Current:    0,
		Max:        2,
		Min:        0,
	}

	err := pool.ScaleUp()
	if err == nil {
		t.Fatal("Expected an error, got none")
	}
	if pool.Current != 0 {
		t.Errorf("Expected Current to remain 0, got %d", pool.Current)
	}
}

func TestScaleDown_Success(t *testing.T) {
	runner := &MockRunner{}
	pool := &RepoPool{
		Name:       "test-pool",
		Owner:      "test-owner",
		Repo:       "test-repo",
		RunnerType: runner,
		Current:    0,
		Max:        2,
		Min:        0,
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
	pool := &RepoPool{
		Name:       "test-pool",
		Owner:      "test-owner",
		Repo:       "test-repo",
		RunnerType: runner,
		Current:    0,
		Max:        2,
		Min:        0,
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
	// Set up a temporary config file for testing
	configContent := `
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: mock_runner
`
	err := testutils.InitTestconfig(t, configContent)
	if err != nil {
		t.Fatalf("Failed to init test config")
	}

	runners := map[string]*DockerRunner{
		"mock_runner": {},
	}

	pools := RepoPoolsFromConfig(runners)
	if len(pools) != 1 {
		t.Fatalf("Expected 1 pool, got %d", len(pools))
	}
	if pools["test-pool"].Max != 2 {
		t.Errorf("Expected max to be 2, got %d", pools["test-pool"].Max)
	}
}

func TestPoolsFromConfigMissingRunnerType(t *testing.T) {
	// Set up a temporary config file for testing
	configContent := `
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: missing_runner
`
	err := testutils.InitTestconfig(t, configContent)
	if err != nil {
		t.Fatalf("Failed to init test config")
	}

	runners := map[string]*DockerRunner{
		"mock_runner": {},
	}

	pools := RepoPoolsFromConfig(runners)
	if len(pools) != 0 {
		t.Fatalf("Expected 0 pool, got %d", len(pools))
	}
}
