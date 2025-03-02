package gh

import (
	"errors"
	"testing"

	"github.com/bombfork/gg-runners/internal/testutils"
)

// MockOrgRunner is a mock implementation of the Runner interface for testing
type MockOrgRunner struct {
	shouldFail bool
}

func (m *MockOrgRunner) CreateInRepo(pool *RepoPool) error {
	return errors.New("OrgPools shouldn't create Repo Runners")
}

func (m *MockOrgRunner) CreateInOrg(pool *OrgPool) error {
	if m.shouldFail {
		return errors.New("failed to create runner")
	}
	return nil
}

func TestOrgScaleUp_Success(t *testing.T) {
	runner := &MockOrgRunner{}
	pool := &OrgPool{
		Name:       "test-pool",
		Owner:      "test-owner",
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

func TestOrgScaleUp_MaxCapacity(t *testing.T) {
	runner := &MockOrgRunner{}
	pool := &OrgPool{
		Name:       "test-pool",
		Owner:      "test-owner",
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

func TestOrgScaleUp_CreateFailure(t *testing.T) {
	runner := &MockOrgRunner{shouldFail: true}
	pool := &OrgPool{
		Name:       "test-pool",
		Owner:      "test-owner",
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

func TestOrgScaleDown_Success(t *testing.T) {
	runner := &MockOrgRunner{}
	pool := &OrgPool{
		Name:       "test-pool",
		Owner:      "test-owner",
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

func TestOrgScaleDown_EmptyPool(t *testing.T) {
	runner := &MockOrgRunner{}
	pool := &OrgPool{
		Name:       "test-pool",
		Owner:      "test-owner",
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

func TestOrgPoolsFromConfig(t *testing.T) {
	// Set up a temporary config file for testing
	configContent := `
org_pools:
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

	pools := OrgPoolsFromConfig(runners)
	if len(pools) != 1 {
		t.Fatalf("Expected 1 pool, got %d", len(pools))
	}
	if pools["test-pool"].Max != 2 {
		t.Errorf("Expected max to be 2, got %d", pools["test-pool"].Max)
	}
}

func TestOrgPoolsFromConfigMissingRunnerType(t *testing.T) {
	// Set up a temporary config file for testing
	configContent := `
org_pools:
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

	pools := OrgPoolsFromConfig(runners)
	if len(pools) != 0 {
		t.Fatalf("Expected 0 pool, got %d", len(pools))
	}
}
