package pools

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bombfork/gg-runners/internal/runners"
	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func resetPools() {
	instance = &pools{
		pools: make(map[string]Pool, 0),
	}
}

func TestMain(m *testing.M) {
	testutils.SilenceLogger()
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestInitPoolsFromConfig_Success(t *testing.T) {
	resetPools()
	configContent := `
org_pools:
  - name: test-org-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: mock_runner
repo_pools:
  - name: test-repo-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: mock_runner
`
	t.Log("Config content:", configContent)
	testutils.InitTestconfig(t, configContent)

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	runners.AddRunner(rnr)

	t.Log("Before InitPoolsFromConfig")
	InitPoolsFromConfig()
	op, opFound := GetPoolByName("test-org-pool")
	rp, rpFound := GetPoolByName("test-repo-pool")

	t.Log("After InitPoolsFromConfig")
	assert.Equal(t, 2, Len())
	assert.True(t, opFound)
	assert.Equal(t, 2, op.GetMaxLoad())
	assert.True(t, rpFound)
	assert.Equal(t, 2, rp.GetMaxLoad())
	rnr.AssertExpectations(t)
}

func TestInitPoolsFromConfig_WithScaleUp(t *testing.T) {
	resetPools()
	configContent := `
org_pools:
  - name: test-org-pool
    owner: test-owner
    min: 1
    max: 2
    runner_type: mock_runner
repo_pools:
  - name: test-repo-pool
    owner: test-owner
    repo: test-repo
    min: 1
    max: 2
    runner_type: mock_runner
`
	testutils.InitTestconfig(t, configContent)

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	rnr.On("CreateInOrgWithPat", mock.Anything, mock.Anything).Return(func() {}, nil)
	rnr.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, nil)
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	fmt.Println("testb")
	op, opFound := GetPoolByName("test-org-pool")
	rp, rpFound := GetPoolByName("test-repo-pool")

	assert.Equal(t, 2, Len())
	assert.True(t, opFound)
	assert.Equal(t, 1, op.GetCurrentLoad())
	assert.True(t, rpFound)
	assert.Equal(t, 1, rp.GetCurrentLoad())
	rnr.AssertExpectations(t)
}

func TestInitPoolsFromConfig_MissingConfig(t *testing.T) {
	resetPools()
	testutils.InitTestconfig(t, "")

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	op, opFound := GetPoolByName("test-org-pool")
	rp, rpFound := GetPoolByName("test-repo-pool")

	assert.Equal(t, 0, Len())
	assert.False(t, opFound)
	assert.Nil(t, op)
	assert.False(t, rpFound)
	assert.Nil(t, rp)
	rnr.AssertExpectations(t)
}

func TestInitPoolsFromConfig_WithScaleUpError(t *testing.T) {
	resetPools()
	configContent := `
org_pools:
  - name: test-org-pool
    owner: test-owner
    min: 1
    max: 2
    runner_type: mock_runner
repo_pools:
  - name: test-repo-pool
    owner: test-owner
    repo: test-repo
    min: 1
    max: 2
    runner_type: mock_runner
`
	testutils.InitTestconfig(t, configContent)

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	rnr.On("CreateInOrgWithPat", mock.Anything, mock.Anything).Return(func() {}, errors.New("Couldn't scale up"))
	rnr.On("CreateInRepoWithPat", mock.Anything, mock.Anything, mock.Anything).Return(func() {}, errors.New("Couldn't scale up"))
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	op, opFound := GetPoolByName("test-org-pool")
	rp, rpFound := GetPoolByName("test-repo-pool")

	assert.Equal(t, 2, Len())
	assert.True(t, opFound)
	assert.Equal(t, 0, op.GetCurrentLoad())
	assert.True(t, rpFound)
	assert.Equal(t, 0, rp.GetCurrentLoad())
	rnr.AssertExpectations(t)
}

func TestInitPoolsFromConfig_MissingRunnerType(t *testing.T) {
	resetPools()
	configContent := `
org_pools:
  - name: missing-runner-org-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: missing_runner
repo_pools:
  - name: missing-runner-repo-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: missing_runner
`
	testutils.InitTestconfig(t, configContent)

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	op, opFound := GetPoolByName("test-org-pool")
	rp, rpFound := GetPoolByName("test-repo-pool")

	assert.Equal(t, 0, Len())
	assert.False(t, opFound)
	assert.Nil(t, op)
	assert.False(t, rpFound)
	assert.Nil(t, rp)
	rnr.AssertExpectations(t)
}

func TestGetPoolsForLabels(t *testing.T) {
	resetPools()
	configContent := `
org_pools:
  - name: test-org-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: mock_runner
repo_pools:
  - name: test-repo-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: mock_runner
`
	testutils.InitTestconfig(t, configContent)

	rnr := &mocks.RunnerMock{}
	rnr.On("GetName").Return("mock_runner")
	rnr.On("GetLabels").Return([]string{"test-label"})
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	op := GetOrgPoolForLabels([]string{"test-label"})
	assert.NotNil(t, op)
	rp := GetRepoPoolForLabels([]string{"test-label"}, "test-repo")
	assert.NotNil(t, rp)
	op2 := GetOrgPoolForLabels([]string{"missing-test-label"})
	assert.Nil(t, op2)
	rp2 := GetRepoPoolForLabels([]string{"test-label"}, "missing-test-repo")
	assert.Nil(t, rp2)
	rnr.AssertExpectations(t)
}
