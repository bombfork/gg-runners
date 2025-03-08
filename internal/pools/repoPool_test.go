package pools

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
	"github.com/bombfork/gg-runners/pkg/runner"
)

func TestRepoScaleUp_Success(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepo", "test-pool").Return(nil)
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.NoError(t, err)
	assert.Equal(t, 1, pool.current)
}

func TestRepoScaleUp_MaxCapacity(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    2,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 2, pool.current)
}

func TestRepoScaleUp_CreateFailure(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepo", "test-pool").Return(errors.New("Couldn't create runner in repo"))
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestRepoScaleDown_Success(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    1,
		max:        2,
		min:        0,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestRepoScaleDown_EmptyRepoPool(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleDown()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestRepoPoolsFromConfig(t *testing.T) {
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
	testutils.InitTestconfig(t, configContent)

	runners := map[string]runner.Runner{
		"mock_runner": &mocks.RunnerMock{},
	}

	initRepoPoolsFromConfig(runners)
	p, ok := GetRepoPoolByName("test-pool")

	assert.True(t, ok)
	assert.Equal(t, 2, p.GetMax())
}

func TestRepoPoolsFromConfigMissingRunnerType(t *testing.T) {
	configContent := `
repo_pools:
  - name: missing-runner-repo-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: missing_runner
`
	testutils.InitTestconfig(t, configContent)

	runners := map[string]runner.Runner{
		"mock_runner": &mocks.RunnerMock{},
	}

	initRepoPoolsFromConfig(runners)
	p, ok := GetRepoPoolByName("missing-runner-repo-pool")

	assert.False(t, ok)
	assert.Nil(t, p)
}
