package github

import (
	"log"
	"os"
)

type envTokenProviderImpl struct {
	token string
}

func NewEnvTokenProvider() TokenProvider {
	log.Println("Creating a new EnvTokenProvider")
	token, isSetToken := os.LookupEnv("GITHUB_TOKEN")
	if !isSetToken {
		log.Fatal("GITHUB_TOKEN environment variable is not set")
	}
	log.Println("GITHUB_TOKEN environment variable is set, storing the token")
	return &envTokenProviderImpl{
		token: token,
	}
}

func (t *envTokenProviderImpl) GetToken() (string, error) {
	return t.token, nil
}
