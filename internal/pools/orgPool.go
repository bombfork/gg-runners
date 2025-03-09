package pools

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gg-runners/pkg/runner"
)

type OrgPool interface {
	ScaleUp() error
	ScaleDown() error
	GetName() string
	GetOwner() string
	GetRunnerType() runner.Runner
	GetToken() string
	GetCurrent() int
	GetMin() int
	GetMax() int
}

type OrgPoolImpl struct {
	name       string
	owner      string
	runnerType runner.Runner
	current    int
	token      string
	min        int
	max        int
	mu         sync.Mutex
}

func (p *OrgPoolImpl) GetName() string {
	return p.name
}

func (p *OrgPoolImpl) GetOwner() string {
	return p.owner
}

func (p *OrgPoolImpl) GetRunnerType() runner.Runner {
	return p.runnerType
}

func (p *OrgPoolImpl) GetToken() string {
	return p.token
}

func (p *OrgPoolImpl) GetCurrent() int {
	return p.current
}

func (p *OrgPoolImpl) GetMin() int {
	return p.min
}

func (p *OrgPoolImpl) GetMax() int {
	return p.max
}

func (p *OrgPoolImpl) ScaleUp() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current >= p.max {
		log.Printf("Cannot scale up org pool '%s' because it has no room left. (%d/%d)", p.name, p.current, p.max)
		return fmt.Errorf("Pool %s is at max capacity and cannot scale up.", p.name)
	}
	err, callback := p.runnerType.CreateInOrg(p.owner, p.token)
	if err != nil {
		log.Printf("Org pool %s couldn't scale up : %v", p.name, err)
		return err
	}
	p.current += 1
	log.Printf("Scaled up org pool %s. (%d/%d)", p.name, p.current, p.max)
	go func() {
		callback()
		if err := p.ScaleDown(); err != nil {
			log.Printf("Couldn't scale down pool %s. (%d/%d)", p.name, p.current, p.max)
		}
	}()
	return nil
}

func (p *OrgPoolImpl) ScaleDown() error {
	p.mu.Lock()
	if p.current == 0 {
		return fmt.Errorf("Cannot scale down org pool '%s' because it is currently empty. (%d/%d)", p.name, p.current, p.max)
	}
	p.current -= 1
	p.mu.Unlock()
	log.Printf("Scaled down org pool %s. (%d/%d)", p.name, p.current, p.max)
	if p.current < p.min {
		if err := p.ScaleUp(); err != nil {
			return err
		}
	}
	return nil
}
