package github

type TokenProvider interface {
	GetToken() (string, error)
}
