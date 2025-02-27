package webhooks

import (
	"time"
)

type Sender struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type Owner struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type Repository struct {
	AllowForking  bool     `json:"allow_forking"`
	ArchiveUrl    string   `json:"archive_url"`
	Archived      bool     `json:"archived"`
	DefaultBranch string   `json:"default_branch"`
	Name          string   `json:"name"`
	Owner         Owner    `json:"owner"`
	Topics        []string `json:"topics"`
	Visibility    string   `json:"visibility"`
}

type WorkflowJob struct {
	CheckRunUrl     string    `json:"chek_run_url"`
	CompletedAt     time.Time `json:"Completed_at"`
	Conclusion      string    `json:"conclusion"`
	CreatedAt       time.Time `json:"created_at"`
	HeadBranch      string    `json:"head_branch"`
	HeadSHA         string    `json:"head_sha"`
	HtmlUrl         string    `json:"html_url"`
	Id              int       `json:"id"`
	Labels          []string  `json:"labels"`
	Name            string    `json:"name"`
	RunAttempt      int       `json:"run_attempt"`
	RunID           int       `json:"run_id"`
	RunUrl          string    `json:"run_url"`
	RunnerGroupId   int       `json:"runner_group_id"`
	RunnerGroupName string    `json:"runner_group_name"`
	RunnerId        int       `json:"runner_id"`
	RunnerName      string    `json:"runner_name"`
	StartedAt       time.Time `json:"started_at"`
	Status          string    `json:"status"`
	Steps           []string  `json:"steps"`
	Url             string    `json:"url"`
	WorkflowName    string    `json:"workflow_name"`
}

type WorkflowJobQueuedPayload struct {
	Action      string      `json:"action"`
	Repository  Repository  `json:"repository"`
	Sender      Sender      `json:"sender"`
	WorkflowJob WorkflowJob `json:"workflow_job"`
}
