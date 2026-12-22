package pools

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gh-token-go/ghtoken"

	"github.com/bombfork/gg-runners/internal/metrics"
	"github.com/bombfork/gg-runners/pkg/runner"
)

type Pool interface {
	ScaleUp() error
	ScaleDown() error
	GetName() string
	GetOwner() string
	GetRepo() string
	GetRunnerType() runner.Runner
	GetToken() string
	GetCurrentLoad() int
	GetMinLoad() int
	GetMaxLoad() int
	IsOrgPool() bool
}

type PoolImpl struct {
	name          string
	owner         string
	repo          string
	runnerType    runner.Runner
	current       int
	tokenProvider ghtoken.GhTokenProvider
	min           int
	max           int
	isOrgPool     bool
	mu            sync.Mutex
}

func (p *PoolImpl) IsOrgPool() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.isOrgPool
}

func (p *PoolImpl) GetName() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.name
}

func (p *PoolImpl) GetOwner() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.owner
}

func (p *PoolImpl) GetRepo() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.repo
}

func (p *PoolImpl) GetRunnerType() runner.Runner {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.runnerType
}

func (p *PoolImpl) GetToken() string {
	token, err := p.tokenProvider.GetToken()
	if err != nil {
		log.Printf("Error getting token for pool %s: %s", p.name, redactSecrets(err))
		return ""
	}
	return token
}

func (p *PoolImpl) GetCurrentLoad() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current
}

func (p *PoolImpl) GetMinLoad() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.min
}

func (p *PoolImpl) GetMaxLoad() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.max
}

func (p *PoolImpl) ScaleUp() error {
	if p.isOrgPool {
		return p.scaleUpOrgPool()
	} else {
		return p.scaleUpRepoPool()
	}
}

func (p *PoolImpl) scaleUpOrgPool() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current >= p.max {
		log.Printf("Cannot scale up org pool '%s' because it has no room left. (%d/%d)", p.name, p.current, p.max)
		return fmt.Errorf("pool %s is at max capacity and cannot scale up", p.name)
	}
	callback, err := p.runnerType.CreateInOrgWithPat(p.owner, p.GetToken())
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
	metrics.TotalRunnersGauge.Inc()
	return nil
}

func (p *PoolImpl) scaleUpRepoPool() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current >= p.max {
		log.Printf("Cannot Scale up repo pool '%s' because it has no room left. (%d/%d)", p.name, p.current, p.max)
		return fmt.Errorf("pool %s is at max capacity and cannot scale up", p.name)
	}
	callback, err := p.runnerType.CreateInRepoWithPat(p.owner, p.repo, p.GetToken())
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
	metrics.TotalRunnersGauge.Inc()
	return nil
}

func (p *PoolImpl) ScaleDown() error {
	if p.isOrgPool {
		return p.scaleDownOrgPool()
	} else {
		return p.scaleDownRepoPool()
	}
}

func (p *PoolImpl) scaleDownOrgPool() error {
	p.mu.Lock()
	if p.current == 0 {
		return fmt.Errorf("cannot scale down org pool '%s' because it is currently empty. (%d/%d)", p.name, p.current, p.max)
	}
	p.current -= 1
	log.Printf("Scaled down org pool %s. (%d/%d)", p.name, p.current, p.max)
	if p.current < p.min {
		p.mu.Unlock()
		if err := p.ScaleUp(); err != nil {
			return err
		}
		p.mu.Lock()
	}
	p.mu.Unlock()
	metrics.TotalRunnersGauge.Dec()
	return nil
}

func (p *PoolImpl) scaleDownRepoPool() error {
	p.mu.Lock()
	if p.current == 0 {
		return fmt.Errorf("cannot scale down repo pool '%s' because it is currently empty. (%d/%d)", p.name, p.current, p.max)
	}
	p.current -= 1
	log.Printf("Scaled down repo pool %s. (%d/%d)", p.name, p.current, p.max)
	if p.current < p.min {
		p.mu.Unlock()
		if err := p.ScaleUp(); err != nil {
			return err
		}
		p.mu.Lock()
	}
	p.mu.Unlock()
	metrics.TotalRunnersGauge.Dec()
	return nil
}
