package mocks

import (
	"github.com/bombfork/gg-runners/pkg/runner"
	"github.com/stretchr/testify/mock"
)

type OrgPoolMock struct {
	mock.Mock
}

func (m *OrgPoolMock) GetName() string {
	args := m.Called()
	return args.String(0)
}

func (m *OrgPoolMock) GetOwner() string {
	args := m.Called()
	return args.String(0)
}

func (m *OrgPoolMock) GetRunnerType() runner.Runner {
	args := m.Called()
	return args.Get(0).(runner.Runner)
}

func (m *OrgPoolMock) GetToken() string {
	args := m.Called()
	return args.String(0)
}

func (m *OrgPoolMock) GetCurrent() int {
	args := m.Called()
	return args.Int(0)
}

func (m *OrgPoolMock) GetMin() int {
	args := m.Called()
	return args.Int(0)
}

func (m *OrgPoolMock) GetMax() int {
	args := m.Called()
	return args.Int(0)
}

func (m *OrgPoolMock) ScaleUp() error {
	args := m.Called()
	return args.Error(0)
}

func (m *OrgPoolMock) ScaleDown() error {
	args := m.Called()
	return args.Error(0)
}
