package runners

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/bombfork/gg-runners/internal/testutils/mocks"
	"github.com/bombfork/gg-runners/pkg/runner"
)

func resetRunners() {
	instance = &runners{
		runners: make(map[string]runner.Runner, 0),
	}
}

func TestInitDockerRunnersFromConfig_Success(t *testing.T) {
	resetRunners()
	mockClient := &mocks.DockerClientMock{}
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
	InitDockerRunnersFromConfig(mockClient)

	assert.Equal(t, 2, Len())

	runner1, ok := GetFromName("runner1")
	assert.True(t, ok)
	assert.Equal(t, "runner1", runner1.GetName())
	assert.Equal(t, "runner1-image", runner1.(*DockerRunnerImpl).GetImage())
	assert.Equal(t, []string{"label1", "label2"}, runner1.GetLabels())

	runner2, ok := GetFromName("runner2")
	assert.True(t, ok)
	assert.Equal(t, "runner2", runner2.GetName())
	assert.Equal(t, "runner2-image", runner2.(*DockerRunnerImpl).GetImage())
	assert.Equal(t, []string{"label3", "label4"}, runner2.GetLabels())
}

func TestDockerRunnersFromConfig_EmptyConfiguration(t *testing.T) {
	resetRunners()
	mockClient := &mocks.DockerClientMock{}
	configContent := `runners:`
	testutils.InitTestconfig(t, configContent)

	InitDockerRunnersFromConfig(mockClient)
	assert.Equal(t, 0, Len())
}

func TestInitDockerRunnersFromConfig_MissingConfiguration(t *testing.T) {
	resetRunners()
	mockClient := &mocks.DockerClientMock{}
	configContent := ``
	testutils.InitTestconfig(t, configContent)

	InitDockerRunnersFromConfig(mockClient)
	assert.Equal(t, 0, Len())
}
