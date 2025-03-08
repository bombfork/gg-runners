package runners

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bombfork/gg-runners/internal/docker"
	"github.com/bombfork/gg-runners/internal/pools"
	"github.com/bombfork/gg-runners/internal/testutils"
)

func TestDockerRunner_CreateInRepo(t *testing.T) {
	t.Run("successful container creation and start", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerStart", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything)

		configContent := `
runners:
  - name: runner1
    image: runner1-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: runner1
`
		testutils.InitTestconfig(t, configContent)
		runners := DockerRunnersFromConfig(mockClient)
		pools.InitPoolsFromConfig(runners)

		err := runners["runner1"].CreateInRepo("test-pool")

		assert.NoError(t, err)

		mockClient.AssertCalled(t, "ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockClient.AssertCalled(t, "ContainerStart", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("error creating container", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("test error"))

		configContent := `
runners:
  - name: runner1
    image: runner1-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: runner1
`
		testutils.InitTestconfig(t, configContent)
		runners := DockerRunnersFromConfig(mockClient)
		pools.InitPoolsFromConfig(runners)

		err := runners["runner1"].CreateInRepo("test-pool")

		assert.Error(t, err)

		mockClient.AssertExpectations(t)
	})
}

func TestDockerRunner_CreateInOrg(t *testing.T) {
	t.Run("successful container creation and start", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerStart", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything)

		configContent := `
runners:
  - name: runner1
    image: runner1-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: runner1
`
		testutils.InitTestconfig(t, configContent)
		runners := DockerRunnersFromConfig(mockClient)
		pools.InitPoolsFromConfig(runners)

		err := runners["runner1"].CreateInRepo("test-pool")

		assert.NoError(t, err)

		mockClient.AssertCalled(t, "ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockClient.AssertCalled(t, "ContainerStart", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("error creating container", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("test error"))

		configContent := `
runners:
  - name: runner1
    image: runner1-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: runner1
`
		testutils.InitTestconfig(t, configContent)
		runners := DockerRunnersFromConfig(mockClient)
		pools.InitPoolsFromConfig(runners)

		err := runners["runner1"].CreateInRepo("test-pool")

		assert.Error(t, err)

		mockClient.AssertExpectations(t)
	})
}

func TestDockerRunnersFromConfig(t *testing.T) {
	t.Run("successful runner creation", func(t *testing.T) {
		// Set up a temporary config file for testing
		configContent := `
runners:
  - name: runner1
    image: runner1-image
    labels:
      - label1
      - label2
  - name: runner2
    image: runner2-image
    labels:
      - label3
      - label4
`
		testutils.InitTestconfig(t, configContent)

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		require.Len(t, runners, 2)

		runner1, ok := runners["runner1"]
		require.True(t, ok)
		assert.Equal(t, "runner1", runner1.GetName())
		assert.Equal(t, "runner1-image", runner1.(*DockerRunnerImpl).GetImage())
		assert.Equal(t, []string{"label1", "label2"}, runner1.GetLabels())

		runner2, ok := runners["runner2"]
		require.True(t, ok)
		assert.Equal(t, "runner2", runner2.GetName())
		assert.Equal(t, "runner2-image", runner2.(*DockerRunnerImpl).GetImage())
		assert.Equal(t, []string{"label3", "label4"}, runner2.GetLabels())
	})

	t.Run("empty runners configuration", func(t *testing.T) {
		// Set up a temporary config file for testing
		configContent := `runners:`
		testutils.InitTestconfig(t, configContent)

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		assert.Empty(t, runners)
	})

	t.Run("missing runner configuration", func(t *testing.T) {
		// Set up a temporary config file for testing
		configContent := ``
		testutils.InitTestconfig(t, configContent)

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		assert.Empty(t, runners)
	})
}
