package gh

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bombfork/gg-runners/internal/docker"
	"github.com/bombfork/gg-runners/internal/testutils"
)

func TestDockerRunner_Create(t *testing.T) {
	t.Run("successful container creation and start", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerStart", mock.Anything, mock.Anything, mock.Anything).Return(nil)
		mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything)

		runner := &DockerRunner{
			Name:   "test-runner",
			Labels: []string{"label1", "label2"},
			Image:  "test-image",
			Client: mockClient,
		}

		pool := &Pool{Name: "test-pool"}
		err := runner.Create(pool, "test-owner", "test-repo", "test-token")
		assert.NoError(t, err)

		mockClient.AssertCalled(t, "ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockClient.AssertCalled(t, "ContainerStart", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("error creating container", func(t *testing.T) {
		mockClient := &docker.DockerClientMock{}
		mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("test error"))

		runner := &DockerRunner{
			Name:   "test-runner",
			Labels: []string{"label1", "label2"},
			Image:  "test-image",
			Client: mockClient,
		}

		pool := &Pool{Name: "test-pool"}
		err := runner.Create(pool, "test-owner", "test-repo", "test-token")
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
		err := testutils.InitTestconfig(t, configContent)
		if err != nil {
			t.Fatalf("Failed to init test config")
		}

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		require.Len(t, runners, 2)

		runner1, ok := runners["runner1"]
		require.True(t, ok)
		assert.Equal(t, "runner1", runner1.Name)
		assert.Equal(t, "runner1-image", runner1.Image)
		assert.Equal(t, []string{"label1", "label2"}, runner1.Labels)

		runner2, ok := runners["runner2"]
		require.True(t, ok)
		assert.Equal(t, "runner2", runner2.Name)
		assert.Equal(t, "runner2-image", runner2.Image)
		assert.Equal(t, []string{"label3", "label4"}, runner2.Labels)
	})

	t.Run("empty runners configuration", func(t *testing.T) {
		// Set up a temporary config file for testing
		configContent := `runners:`
		err := testutils.InitTestconfig(t, configContent)
		if err != nil {
			t.Fatalf("Failed to init test config")
		}

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		assert.Empty(t, runners)
	})

	t.Run("missing runner configuration", func(t *testing.T) {
		// Set up a temporary config file for testing
		configContent := ``
		err := testutils.InitTestconfig(t, configContent)
		if err != nil {
			t.Fatalf("Failed to init test config")
		}

		mockClient := &docker.DockerClientMock{}

		runners := DockerRunnersFromConfig(mockClient)
		assert.Empty(t, runners)
	})
}
