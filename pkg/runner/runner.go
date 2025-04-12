package runner

type Runner interface {
	CreateInRepoWithPat(owner, repo, token string) (func(), error)
	CreateInOrgWithPat(owner, token string) (func(), error)
	CreateInRepoWithGhApp(owner, repo string, appId, appInstId int, privKeyFile string) (func(), error)
	CreateInOrgWithGhApp(owner string, appId, appInstId int, privKeyfile string) (func(), error)
	GetName() string
	GetLabels() []string
}
