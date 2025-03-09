package runner

type Runner interface {
	CreateInRepo(owner, repo, token string) (error, func())
	CreateInOrg(owner, token string) (error, func())
	GetName() string
	GetLabels() []string
}
