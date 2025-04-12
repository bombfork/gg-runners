package runners

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
)

func TestMain(m *testing.M) {
	testutils.SilenceLogger()
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestDockerRunnerCreateInRepoWithPat_Success(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockClient.On("ContainerStart", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	statusCh := make(chan container.WaitResponse, 1)
	errCh := make(chan error, 1)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything).Return(statusCh, errCh)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything)

	configContent := `
runners:
  - name: test-runner
    image: test-runner-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: test-runner
`
	testutils.InitTestconfig(t, configContent)
	InitDockerRunnersFromConfig(mockClient)

	rnr, ok := GetFromName("test-runner")
	assert.True(t, ok)
	assert.NotNil(t, rnr)

	_, err := rnr.CreateInRepoWithPat("test-owner", "test-repo", "ghp_abcd1234")
	assert.NoError(t, err)

	mockClient.AssertCalled(t, "ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	mockClient.AssertCalled(t, "ContainerStart", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestDockerRunnerCreateInRepoWithPat_ErrorCreatingContainer(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("test error"))

	configContent := `
runners:
  - name: test-runner
    image: test-runner-image
    labels:
      - label1
      - label2
repo_pools:
  - name: test-pool
    owner: test-owner
    repo: test-repo
    min: 0
    max: 2
    runner_type: test-runner
`
	testutils.InitTestconfig(t, configContent)
	InitDockerRunnersFromConfig(mockClient)

	rnr, ok := GetFromName("test-runner")
	assert.True(t, ok)
	assert.NotNil(t, rnr)

	_, err := rnr.CreateInRepoWithPat("test-owner", "test-repo", "ghp_abcd1234")
	assert.Error(t, err)

	mockClient.AssertExpectations(t)
}

func TestDockerRunnerCreateInOrgWithPat_Success(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockClient.On("ContainerStart", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	statusCh := make(chan container.WaitResponse, 1)
	errCh := make(chan error, 1)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything).Return(statusCh, errCh)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything)

	configContent := `
runners:
  - name: test-runner
    image: test-runner-image
    labels:
      - label1
      - label2
org_pools:
  - name: test-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: test-runner
`
	testutils.InitTestconfig(t, configContent)
	InitDockerRunnersFromConfig(mockClient)

	rnr, ok := GetFromName("test-runner")
	assert.True(t, ok)
	assert.NotNil(t, rnr)

	_, err := rnr.CreateInOrgWithPat("test-owner", "ghp_abcd1234")
	assert.NoError(t, err)

	mockClient.AssertCalled(t, "ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	mockClient.AssertCalled(t, "ContainerStart", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestDockerRunnerCreateInOrgWithPat_ErrorCreatingContainer(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	mockClient.On("ContainerCreate", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(errors.New("test error"))

	configContent := `
runners:
  - name: test-runner
    image: test-runner-image
    labels:
      - label1
      - label2
org_pools:
  - name: test-pool
    owner: test-owner
    min: 0
    max: 2
    runner_type: test-runner
`
	testutils.InitTestconfig(t, configContent)
	InitDockerRunnersFromConfig(mockClient)

	rnr, ok := GetFromName("test-runner")
	assert.True(t, ok)
	assert.NotNil(t, rnr)

	_, err := rnr.CreateInOrgWithPat("test-owner", "ghp_abcd1234")
	assert.Error(t, err)

	mockClient.AssertExpectations(t)
}

func TestWaitForContainer_ReturnContainerStatusCode(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	statusCh := make(chan container.WaitResponse, 1)
	errCh := make(chan error, 1)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything).Return(statusCh, errCh)
	statusCh <- container.WaitResponse{
		StatusCode: 42,
	}
	res, err := waitForContainer(context.Background(), mockClient, "12345678abcdefgh")
	assert.NoError(t, err)
	assert.Equal(t, int64(42), res)
}

func TestWaitForContainer_ReturnError(t *testing.T) {
	mockClient := &mocks.DockerClientMock{}
	statusCh := make(chan container.WaitResponse, 1)
	errCh := make(chan error, 1)
	mockClient.On("ContainerWait", mock.Anything, mock.Anything, mock.Anything).Return(statusCh, errCh)
	errCh <- errors.New("Error waiting for container.")
	res, err := waitForContainer(context.Background(), mockClient, "12345678abcdefgh")
	assert.Error(t, err)
	assert.Equal(t, int64(0), res)
}
