package mocks

import (
	"github.com/bombfork/gg-runners/pkg/runner"
	"github.com/stretchr/testify/mock"
)

type RepoPoolMock struct {
	mock.Mock
}

func (m *RepoPoolMock) GetName() string {
	args := m.Called()
	return args.String(0)
}

func (m *RepoPoolMock) GetOwner() string {
	args := m.Called()
	return args.String(0)
}

func (m *RepoPoolMock) GetRepo() string {
	args := m.Called()
	return args.String(0)
}

func (m *RepoPoolMock) GetRunnerType() runner.Runner {
	args := m.Called()
	return args.Get(0).(runner.Runner)
}

func (m *RepoPoolMock) GetToken() string {
	args := m.Called()
	return args.String(0)
}

func (m *RepoPoolMock) GetCurrent() int {
	args := m.Called()
	return args.Int(0)
}

func (m *RepoPoolMock) GetMin() int {
	args := m.Called()
	return args.Int(0)
}

func (m *RepoPoolMock) GetMax() int {
	args := m.Called()
	return args.Int(0)
}

func (m *RepoPoolMock) ScaleUp() error {
	args := m.Called()
	return args.Error(0)
}

func (m *RepoPoolMock) ScaleDown() error {
	args := m.Called()
	return args.Error(0)
}
