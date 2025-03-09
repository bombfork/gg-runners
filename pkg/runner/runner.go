package runner

type Runner interface {
	CreateInRepo(owner, repo, token, pool string) error
	CreateInOrg(owner, token, pool string) error
	GetName() string
	GetLabels() []string
}
