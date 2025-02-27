package gh

import (
	"fmt"
	"log"
	"sync"
)

type Pool struct {
	Name       string
	RunnerType Runner
	Current    uint
	Max        uint
	mu         sync.Mutex
}

func (p *Pool) ScaleUp(owner, repo, token string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Current >= p.Max {
		log.Printf("Cannot Scale up Pool '%s' because it has no room left. (%d/%d)", p.Name, p.Current, p.Max)
		return fmt.Errorf("Pool %s is at max capacity and cannot scale up.", p.Name)
	}
	if err := p.RunnerType.Create(p, owner, repo, token); err != nil {
		log.Printf("Pool %s couldn't scale up : %v", p.Name, err)
		return err
	}
	p.Current += 1
	log.Printf("Scaled up pool %s. (%d/%d)", p.Name, p.Current, p.Max)
	return nil
}

func (p *Pool) ScaleDown() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Current == 0 {
		log.Printf("Cannot Scale down Pool '%s' because it is currently empty. (%d/%d)", p.Name, p.Current, p.Max)
		return nil
	}
	p.Current -= 1
	log.Printf("Scaled down pool %s. (%d/%d)", p.Name, p.Current, p.Max)
	return nil
}
