package jobs

import (
	"fmt"
	"os"
	"testing"

	"github.com/bombfork/gg-runners/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func buildJob(id int) Job {
	return Job{
		Id:             id,
		RunId:          id,
		RepositoryName: "test-repo",
		WorkflowName:   "test-workflow",
		HtmlUrl:        fmt.Sprintf("https://github.com/testorg/testrepo/actions/runs/%d", id),
		Labels:         []string{"self-hosted", "something-else"},
	}

}

func TestMain(m *testing.M) {
	testutils.SilenceLogger()
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestExternalUsage(t *testing.T) {
	inputJob := buildJob(1)

	Enqueue(inputJob)

	if Len() != 1 {
		t.Errorf("Expected queue length to 1, got %d", Len())
	}

	j, ok := Dequeue()
	if !ok {
		t.Error("Could not Dequeue")
	}

	assert.Equal(t, inputJob, j)
}

func TestJobQueueSingleton(t *testing.T) {
	jq1 := getInstance()
	jq2 := getInstance()

	if jq1 != jq2 {
		t.Error("JobQueue instances are not the same")
	}

	// Test Enqueue
	j1 := buildJob(1)
	j2 := buildJob(2)
	j3 := buildJob(3)
	jq1.enqueue(j1)
	jq1.enqueue(j2)
	jq1.enqueue(j3)

	if jq1.len() != 3 {
		t.Errorf("Expected queue length to be 3, got %d", jq1.len())
	}

	// Test Dequeue
	job, ok := jq1.dequeue()
	if !ok {
		t.Error("Dequeue returned false, expected true")
	}

	assert.Equal(t, j1, job)

	job, ok = jq1.dequeue()
	if !ok {
		t.Error("Dequeue returned false, expected true")
	}

	assert.Equal(t, j2, job)

	job, ok = jq1.dequeue()
	if !ok {
		t.Error("Dequeue returned false, expected true")
	}

	assert.Equal(t, j3, job)

	// Test empty queue
	job, ok = jq1.dequeue()
	if ok {
		t.Errorf("Dequeue returned %v, expected false", job)
	}

	if jq1.len() != 0 {
		t.Errorf("Expected queue length to be 0, got %d", jq1.len())
	}
}
