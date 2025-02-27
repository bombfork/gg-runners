package gh

type Runner interface {
	Create(pool *Pool, owner, repo, token string) error
}
