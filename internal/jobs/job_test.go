package jobs

import (
	"reflect"
	"testing"
)

func TestJobCreation(t *testing.T) {
	// Create a new Job instance
	job := Job{
		Id:             1,
		RunId:          101,
		RepositoryName: "example/repo",
		WorkflowName:   "CI",
		HtmlUrl:        "http://example.com/job/1",
		Labels:         []string{"label1", "label2"},
	}

	// Check if the values are set correctly
	if job.Id != 1 {
		t.Errorf("Expected Id to be 1, got %d", job.Id)
	}
	if job.RunId != 101 {
		t.Errorf("Expected RunId to be 101, got %d", job.RunId)
	}
	if job.RepositoryName != "example/repo" {
		t.Errorf("Expected RepositoryName to be 'example/repo', got '%s'", job.RepositoryName)
	}
	if job.WorkflowName != "CI" {
		t.Errorf("Expected WorkflowName to be 'CI', got '%s'", job.WorkflowName)
	}
	if job.HtmlUrl != "http://example.com/job/1" {
		t.Errorf("Expected HtmlUrl to be 'http://example.com/job/1', got '%s'", job.HtmlUrl)
	}
	if !reflect.DeepEqual(job.Labels, []string{"label1", "label2"}) {
		t.Errorf("Expected Labels to be ['label1', 'label2'], got %v", job.Labels)
	}
}

func TestJobLabels(t *testing.T) {
	// Create a Job with labels
	job := Job{
		Labels: []string{"urgent", "bug"},
	}

	// Check if the labels are set correctly
	expectedLabels := []string{"urgent", "bug"}
	if !reflect.DeepEqual(job.Labels, expectedLabels) {
		t.Errorf("Expected Labels to be %v, got %v", expectedLabels, job.Labels)
	}

	// Add a new label
	job.Labels = append(job.Labels, "feature")

	// Check if the new label is added
	expectedLabels = append(expectedLabels, "feature")
	if !reflect.DeepEqual(job.Labels, expectedLabels) {
		t.Errorf("Expected Labels to be %v, got %v", expectedLabels, job.Labels)
	}
}
