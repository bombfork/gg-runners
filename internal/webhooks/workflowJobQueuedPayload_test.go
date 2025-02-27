package webhooks

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestSender(t *testing.T) {
	senderJSON := `{"login":"testuser","type":"User"}`
	var sender Sender
	err := json.Unmarshal([]byte(senderJSON), &sender)
	if err != nil {
		t.Errorf("Error unmarshaling Sender: %v", err)
	}

	if sender.Login != "testuser" {
		t.Errorf("Expected Sender.Login to be 'testuser', got '%s'", sender.Login)
	}

	if sender.Type != "User" {
		t.Errorf("Expected Sender.Type to be 'User', got '%s'", sender.Type)
	}
}

func TestOwner(t *testing.T) {
	ownerJSON := `{"login":"testorg","type":"Organization"}`
	var owner Owner
	err := json.Unmarshal([]byte(ownerJSON), &owner)
	if err != nil {
		t.Errorf("Error unmarshaling Owner: %v", err)
	}

	if owner.Login != "testorg" {
		t.Errorf("Expected Owner.Login to be 'testorg', got '%s'", owner.Login)
	}

	if owner.Type != "Organization" {
		t.Errorf("Expected Owner.Type to be 'Organization', got '%s'", owner.Type)
	}
}

func TestRepository(t *testing.T) {
	repositoryJSON := `{
		"allow_forking": true,
		"archive_url": "https://api.github.com/repos/testorg/testrepo/{archive_format}{/ref}",
		"archived": false,
		"default_branch": "main",
		"name": "testrepo",
		"owner": {
			"login": "testorg",
			"type": "Organization"
		},
		"topics": ["topic1", "topic2"],
		"visibility": "public"
	}`
	var repository Repository
	err := json.Unmarshal([]byte(repositoryJSON), &repository)
	if err != nil {
		t.Errorf("Error unmarshaling Repository: %v", err)
	}

	if !repository.AllowForking {
		t.Errorf("Expected Repository.AllowForking to be true, got false")
	}

	if repository.ArchiveUrl != "https://api.github.com/repos/testorg/testrepo/{archive_format}{/ref}" {
		t.Errorf("Expected Repository.ArchiveUrl to be 'https://api.github.com/repos/testorg/testrepo/{archive_format}{/ref}', got '%s'", repository.ArchiveUrl)
	}

	if repository.Archived {
		t.Errorf("Expected Repository.Archived to be false, got true")
	}

	if repository.DefaultBranch != "main" {
		t.Errorf("Expected Repository.DefaultBranch to be 'main', got '%s'", repository.DefaultBranch)
	}

	if repository.Name != "testrepo" {
		t.Errorf("Expected Repository.Name to be 'testrepo', got '%s'", repository.Name)
	}

	if repository.Owner.Login != "testorg" {
		t.Errorf("Expected Repository.Owner.Login to be 'testorg', got '%s'", repository.Owner.Login)
	}

	if repository.Owner.Type != "Organization" {
		t.Errorf("Expected Repository.Owner.Type to be 'Organization', got '%s'", repository.Owner.Type)
	}

	if !reflect.DeepEqual(repository.Topics, []string{"topic1", "topic2"}) {
		t.Errorf("Expected Repository.Topics to be ['topic1', 'topic2'], got %v", repository.Topics)
	}

	if repository.Visibility != "public" {
		t.Errorf("Expected Repository.Visibility to be 'public', got %v", repository.Visibility)
	}
}

func TestWorkflowJob(t *testing.T) {
	workflowJobJSON := `{
		"chek_run_url": "https://api.github.com/repos/testorg/testrepo/check-runs/123456",
		"Completed_at": "2023-04-20T12:34:56Z",
		"conclusion": "success",
		"created_at": "2023-04-20T12:00:00Z",
		"head_branch": "main",
		"head_sha": "abcd1234",
		"html_url": "https://github.com/testorg/testrepo/actions/runs/123456",
		"id": 123456,
		"labels": ["label1", "label2"],
		"name": "Test Workflow",
		"run_attempt": 1,
		"run_id": 123456,
		"run_url": "https://api.github.com/repos/testorg/testrepo/actions/runs/123456",
		"runner_group_id": 1,
		"runner_group_name": "Default",
		"runner_id": 1,
		"runner_name": "runner-01",
		"started_at": "2023-04-20T12:00:00Z",
		"status": "completed",
		"steps": ["step1", "step2"],
		"url": "https://api.github.com/repos/testorg/testrepo/actions/jobs/123456",
		"workflow_name": "Test Workflow"
	}`
	var workflowJob WorkflowJob
	err := json.Unmarshal([]byte(workflowJobJSON), &workflowJob)
	if err != nil {
		t.Errorf("Error unmarshaling WorkflowJob: %v", err)
	}

	if workflowJob.CheckRunUrl != "https://api.github.com/repos/testorg/testrepo/check-runs/123456" {
		t.Errorf("Expected WorkflowJob.CheckRunUrl to be 'https://api.github.com/repos/testorg/testrepo/check-runs/123456', got '%s'", workflowJob.CheckRunUrl)
	}

	completedAt, err := time.Parse(time.RFC3339, "2023-04-20T12:34:56Z")
	if err != nil {
		t.Errorf("Error parsing CompletedAt time: %v", err)
	}
	if !workflowJob.CompletedAt.Equal(completedAt) {
		t.Errorf("Expected WorkflowJob.CompletedAt to be '%s', got '%s'", completedAt, workflowJob.CompletedAt)
	}

	if workflowJob.Conclusion != "success" {
		t.Errorf("Expected WorkflowJob.Conclusion to be 'success', got '%s'", workflowJob.Conclusion)
	}

	createdAt, err := time.Parse(time.RFC3339, "2023-04-20T12:00:00Z")
	if err != nil {
		t.Errorf("Error parsing CreatedAt time: %v", err)
	}
	if !workflowJob.CreatedAt.Equal(createdAt) {
		t.Errorf("Expected WorkflowJob.CreatedAt to be '%s', got '%s'", createdAt, workflowJob.CreatedAt)
	}

	if workflowJob.HeadBranch != "main" {
		t.Errorf("Expected WorkflowJob.HeadBranch to be 'main', got '%s'", workflowJob.HeadBranch)
	}

	if workflowJob.HeadSHA != "abcd1234" {
		t.Errorf("Expected WorkflowJob.HeadSHA to be 'abcd1234', got '%s'", workflowJob.HeadSHA)
	}

	if workflowJob.HtmlUrl != "https://github.com/testorg/testrepo/actions/runs/123456" {
		t.Errorf("Expected WorkflowJob.HtmlUrl to be 'https://github.com/testorg/testrepo/actions/runs/123456', got '%s'", workflowJob.HtmlUrl)
	}

	if workflowJob.Id != 123456 {
		t.Errorf("Expected WorkflowJob.Id to be 123456, got %d", workflowJob.Id)
	}

	if !reflect.DeepEqual(workflowJob.Labels, []string{"label1", "label2"}) {
		t.Errorf("Expected WorkflowJob.Labels to be ['label1', 'label2'], got %v", workflowJob.Labels)
	}

	if workflowJob.Name != "Test Workflow" {
		t.Errorf("Expected WorkflowJob.Name to be 'Test Workflow', got '%s'", workflowJob.Name)
	}

	if workflowJob.RunAttempt != 1 {
		t.Errorf("Expected WorkflowJob.RunAttempt to be 1, got %d", workflowJob.RunAttempt)
	}

	if workflowJob.RunID != 123456 {
		t.Errorf("Expected WorkflowJob.RunID to be 123456, got %d", workflowJob.RunID)
	}

	if workflowJob.RunUrl != "https://api.github.com/repos/testorg/testrepo/actions/runs/123456" {
		t.Errorf("Expected WorkflowJob.RunUrl to be 'https://api.github.com/repos/testorg/testrepo/actions/runs/123456', got '%s'", workflowJob.RunUrl)
	}

	if workflowJob.RunnerGroupId != 1 {
		t.Errorf("Expected WorkflowJob.RunnerGroupId to be 1, got %d", workflowJob.RunnerGroupId)
	}

	if workflowJob.RunnerGroupName != "Default" {
		t.Errorf("Expected WorkflowJob.RunnerGroupName to be 'Default', got '%s'", workflowJob.RunnerGroupName)
	}

	if workflowJob.RunnerId != 1 {
		t.Errorf("Expected WorkflowJob.RunnerId to be 1, got %d", workflowJob.RunnerId)
	}

	if workflowJob.RunnerName != "runner-01" {
		t.Errorf("Expected WorkflowJob.RunnerName to be 'runner-01', got '%s'", workflowJob.RunnerName)
	}

	startedAt, err := time.Parse(time.RFC3339, "2023-04-20T12:00:00Z")
	if err != nil {
		t.Errorf("Error parsing StartedAt time: %v", err)
	}
	if !workflowJob.StartedAt.Equal(startedAt) {
		t.Errorf("Expected WorkflowJob.StartedAt to be '%s', got '%s'", startedAt, workflowJob.StartedAt)
	}

	if workflowJob.Status != "completed" {
		t.Errorf("Expected WorkflowJob.Status to be 'completed', got '%s'", workflowJob.Status)
	}

	if !reflect.DeepEqual(workflowJob.Steps, []string{"step1", "step2"}) {
		t.Errorf("Expected WorkflowJob.Steps to be ['step1', 'step2'], got %v", workflowJob.Steps)
	}

	if workflowJob.Url != "https://api.github.com/repos/testorg/testrepo/actions/jobs/123456" {
		t.Errorf("Expected WorkflowJob.Url to be 'https://api.github.com/repos/testorg/testrepo/actions/jobs/123456', got '%s'", workflowJob.Url)
	}

	if workflowJob.WorkflowName != "Test Workflow" {
		t.Errorf("Expected WorkflowJob.WorkflowName to be 'Test Workflow', got '%s'", workflowJob.WorkflowName)
	}
}
