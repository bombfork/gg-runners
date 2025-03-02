package gh

type Runner interface {
	CreateInRepo(pool *RepoPool) error
	CreateInOrg(pool *OrgPool) error
}
