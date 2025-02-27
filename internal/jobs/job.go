package jobs

type Job struct {
	Id             int
	RunId          int
	RepositoryName string
	WorkflowName   string
	HtmlUrl        string
	Labels         []string
}
