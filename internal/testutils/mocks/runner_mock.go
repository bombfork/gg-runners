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

func (m *RunnerMock) CreateInRepo(poolName string) error {
	args := m.Called(poolName)
	return args.Error(0)
}

func (m *RunnerMock) CreateInOrg(poolName string) error {
	args := m.Called(poolName)
	return args.Error(0)
}
