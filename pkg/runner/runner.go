package runner

type Runner interface {
	CreateInRepo(pool string) error
	CreateInOrg(pool string) error
	GetName() string
	GetLabels() []string
}
