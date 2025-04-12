package mocks

import "github.com/stretchr/testify/mock"

type RunnerMock struct {
	mock.Mock
}

func (m *RunnerMock) GetName() string {
	args := m.Called()
	return args.String(0)
}

func (m *RunnerMock) GetLabels() []string {
	args := m.Called()
	return args.Get(0).([]string)
}

func (m *RunnerMock) GetImage() string {
	args := m.Called()
	return args.String(0)
}

func (m *RunnerMock) CreateInRepoWithPat(owner, repo, token string) (func(), error) {
	args := m.Called(owner, repo, token)
	return args.Get(0).(func()), args.Error(1)
}

func (m *RunnerMock) CreateInOrgWithPat(owner, token string) (func(), error) {
	args := m.Called(owner, token)
	return args.Get(0).(func()), args.Error(1)
}

func (m *RunnerMock) CreateInRepoWithGhApp(owner, repo string, appId, appInstId int, privKeyFile string) (func(), error) {
	args := m.Called(owner, repo, appId, appInstId, privKeyFile)
	return args.Get(0).(func()), args.Error(1)
}

func (m *RunnerMock) CreateInOrgWithGhApp(owner string, appId, appInstId int, privKeyFile string) (func(), error) {
	args := m.Called(owner, appId, appInstId, privKeyFile)
	return args.Get(0).(func()), args.Error(1)
}
