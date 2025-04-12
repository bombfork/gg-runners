package mocks

import (
	"github.com/stretchr/testify/mock"
)

type TokenProviderMock struct {
	mock.Mock
}

func (m *TokenProviderMock) GetToken() (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}
