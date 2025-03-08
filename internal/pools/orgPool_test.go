package pools

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
	"github.com/bombfork/gg-runners/pkg/runner"
)

func TestOrgScaleUp_Success(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInOrg", "test-pool").Return(nil)
	pool := &OrgPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.NoError(t, err)
	assert.Equal(t, 1, pool.current)
}

func TestOrgScaleUp_MaxCapacity(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &OrgPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		runnerType: runner,
		current:    2,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 2, pool.current)
}

func TestOrgScaleUp_CreateFailure(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInOrg", "test-pool").Return(errors.New("Couldn't create runner in org"))
	pool := &OrgPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestOrgScaleDown_Success(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &OrgPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestOrgScaleDown_EmptyPool(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &OrgPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		runnerType: runner,
		current:    0,
		max:        2,
		min:        0,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestOrgPoolsFromConfig(t *testing.T) {
	// Set up a temporary config file for testing
	configContent := `
org_pools:
  - name: test-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: mock_runner
`
	testutils.InitTestconfig(t, configContent)

	runners := map[string]runner.Runner{
		"mock_runner": &mocks.RunnerMock{},
	}

	initOrgPoolsFromConfig(runners)

	assert.Equal(t, 1, Len())
	p, ok := GetOrgPoolByName("test-pool")
	assert.True(t, ok)
	assert.Equal(t, 2, p.GetMax())
}

func TestOrgPoolsFromConfigMissingRunnerType(t *testing.T) {
	// Set up a temporary config file for testing
	configContent := `
org_pools:
  - name: missing-runner-org-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: missing_runner
`
	testutils.InitTestconfig(t, configContent)

	runners := map[string]runner.Runner{
		"mock_runner": &mocks.RunnerMock{},
	}

	initOrgPoolsFromConfig(runners)

	p, ok := GetOrgPoolByName("missing-runner-org-pool")

	assert.False(t, ok)
	assert.Nil(t, p)
}
