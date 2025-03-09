package pools

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func TestRepoPoolStruct(t *testing.T) {
	runner := &mocks.RunnerMock{}
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    1,
		token:      "ghp_abcd1234",
		min:        0,
		max:        2,
	}

	assert.Equal(t, "test-pool", pool.GetName())
	assert.Equal(t, "test-owner", pool.GetOwner())
	assert.Equal(t, "test-repo", pool.GetRepo())
	assert.Equal(t, runner, pool.GetRunnerType())
	assert.Equal(t, "ghp_abcd1234", pool.GetToken())
	assert.Equal(t, 1, pool.GetCurrent())
	assert.Equal(t, 0, pool.GetMin())
	assert.Equal(t, 2, pool.GetMax())
}

func TestRepoScaleUp_Success(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepo", mock.Anything, mock.Anything, mock.Anything).Return(nil, func() {})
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
	runner.On("CreateInRepo", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("Couldn't create runner in repo"), func() {})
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

func TestRepoScaleDown_BelowMin(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepo", mock.Anything, mock.Anything, mock.Anything).Return(nil, func() {})
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    1,
		max:        2,
		min:        1,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 1, pool.current)
}

func TestRepoScaleDown_BelowMinError(t *testing.T) {
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepo", mock.Anything, mock.Anything, mock.Anything).Return(errors.New("Couldn't scale up."), func() {})
	pool := &RepoPoolImpl{
		name:       "test-pool",
		owner:      "test-owner",
		repo:       "test-repo",
		runnerType: runner,
		current:    1,
		max:        2,
		min:        1,
	}

	err := pool.ScaleDown()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestRepoScaleDown_EmptyPool(t *testing.T) {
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
