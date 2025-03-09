package pools

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bombfork/gg-runners/internal/runners"
	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func resetPools() {
	instance = &pools{
		repoPools: make(map[string]RepoPool, 0),
		orgPools:  make(map[string]OrgPool, 0),
	}
}

func TestInitPoolsFromConfig(t *testing.T) {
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
	runners.AddRunner(rnr)

	InitPoolsFromConfig()
	op, opFound := GetOrgPoolByName("test-org-pool")
	rp, rpFound := GetRepoPoolByName("test-repo-pool")

	assert.Equal(t, 2, Len())
	assert.True(t, opFound)
	assert.Equal(t, 2, op.GetMax())
	assert.True(t, rpFound)
	assert.Equal(t, 2, rp.GetMax())
	rnr.AssertExpectations(t)
}

func TestInitPoolsFromConfigMissingRunnerType(t *testing.T) {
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
	op, opFound := GetOrgPoolByName("test-org-pool")
	rp, rpFound := GetRepoPoolByName("test-repo-pool")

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
	rnr.AssertExpectations(t)
}
