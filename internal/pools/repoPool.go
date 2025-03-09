package pools

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gg-runners/pkg/runner"
)

type RepoPool interface {
	ScaleUp() error
	ScaleDown() error
	GetName() string
	GetOwner() string
	GetRepo() string
	GetRunnerType() runner.Runner
	GetToken() string
	GetCurrent() int
	GetMin() int
	GetMax() int
}

type RepoPoolImpl struct {
	name       string
	owner      string
	repo       string
	runnerType runner.Runner
	token      string
	current    int
	min        int
	max        int
	mu         sync.Mutex
}

func (p *RepoPoolImpl) GetName() string {
	return p.name
}

func (p *RepoPoolImpl) GetOwner() string {
	return p.owner
}

func (p *RepoPoolImpl) GetRepo() string {
	return p.repo
}

func (p *RepoPoolImpl) GetRunnerType() runner.Runner {
	return p.runnerType
}

func (p *RepoPoolImpl) GetToken() string {
	return p.token
}

func (p *RepoPoolImpl) GetCurrent() int {
	return p.current
}

func (p *RepoPoolImpl) GetMin() int {
	return p.min
}

func (p *RepoPoolImpl) GetMax() int {
	return p.max
}

func (p *RepoPoolImpl) ScaleUp() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current >= p.max {
		log.Printf("Cannot Scale up repo pool '%s' because it has no room left. (%d/%d)", p.name, p.current, p.max)
		return fmt.Errorf("Pool %s is at max capacity and cannot scale up.", p.name)
	}
	err, callback := p.runnerType.CreateInRepo(p.owner, p.repo, p.token)
	if err != nil {
		log.Printf("Repo pool %s couldn't scale up : %v", p.name, err)
		return err
	}
	p.current += 1
	log.Printf("Scaled up repo pool %s. (%d/%d)", p.name, p.current, p.max)
	go func() {
		callback()
		if err := p.ScaleDown(); err != nil {
			log.Printf("Couldn't scale down pool %s. (%d/%d)", p.name, p.current, p.max)
		}
	}()
	return nil
}

func (p *RepoPoolImpl) ScaleDown() error {
	p.mu.Lock()
	if p.current == 0 {
		return fmt.Errorf("Cannot scale down repo pool '%s' because it is currently empty. (%d/%d)", p.name, p.current, p.max)
	}
	p.current -= 1
	p.mu.Unlock()
	log.Printf("Scaled down repo pool %s. (%d/%d)", p.name, p.current, p.max)
	if p.current < p.min {
		if err := p.ScaleUp(); err != nil {
			return err
		}
	}
	return nil
}
