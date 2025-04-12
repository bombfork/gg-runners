package pools

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func TestRepoPoolStruct(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("ghp_abcd1234", nil)
	runner := &mocks.RunnerMock{}
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		runnerType:    runner,
		current:       1,
		tokenProvider: tokenProvider,
		min:           0,
		max:           2,
	}

	assert.Equal(t, "test-pool", pool.GetName())
	assert.Equal(t, "test-owner", pool.GetOwner())
	assert.Equal(t, "test-repo", pool.GetRepo())
	assert.Equal(t, runner, pool.GetRunnerType())
	assert.Equal(t, "ghp_abcd1234", pool.GetToken())
	assert.Equal(t, 1, pool.GetCurrentLoad())
	assert.Equal(t, 0, pool.GetMinLoad())
	assert.Equal(t, 2, pool.GetMaxLoad())
	tokenProvider.AssertExpectations(t)
}

func TestRepoScaleUp_Success(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("ghp_abcd1234", nil)
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, nil)
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       0,
		max:           2,
		min:           0,
	}

	err := pool.ScaleUp()

	assert.NoError(t, err)
	assert.Equal(t, 1, pool.current)
	tokenProvider.AssertExpectations(t)
}

func TestRepoScaleUp_MaxCapacity(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	runner := &mocks.RunnerMock{}
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       2,
		max:           2,
		min:           0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 2, pool.current)
}

func TestRepoScaleUp_CreateFailure(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("ghp_abcd1234", nil)
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, errors.New("Couldn't create runner in repo"))
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       0,
		max:           2,
		min:           0,
	}

	err := pool.ScaleUp()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
	tokenProvider.AssertExpectations(t)
}

func TestRepoScaleDown_Success(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	runner := &mocks.RunnerMock{}
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       1,
		max:           2,
		min:           0,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 0, pool.current)
}

func TestRepoScaleDown_BelowMin(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("ghp_abcd1234", nil)
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, nil)
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       1,
		max:           2,
		min:           1,
	}

	err := pool.ScaleDown()

	assert.NoError(t, err)
	assert.Equal(t, 1, pool.current)
	tokenProvider.AssertExpectations(t)
}

func TestRepoScaleDown_BelowMinError(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	tokenProvider.On("GetToken").Return("ghp_abcd1234", nil)
	runner := &mocks.RunnerMock{}
	runner.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, errors.New("Couldn't scale up."))
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       1,
		max:           2,
		min:           1,
	}

	err := pool.ScaleDown()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
	tokenProvider.AssertExpectations(t)
}

func TestRepoScaleDown_EmptyPool(t *testing.T) {
	tokenProvider := &mocks.TokenProviderMock{}
	runner := &mocks.RunnerMock{}
	pool := &PoolImpl{
		name:          "test-pool",
		owner:         "test-owner",
		repo:          "test-repo",
		tokenProvider: tokenProvider,
		runnerType:    runner,
		current:       0,
		max:           2,
		min:           0,
	}

	err := pool.ScaleDown()

	assert.Error(t, err)
	assert.Equal(t, 0, pool.current)
}
