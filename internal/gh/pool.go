package gh

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gg-runners/internal/config"
)

type Pool struct {
	Name       string
	RunnerType Runner
	Current    int
	Max        int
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

func PoolsFromConfig(runners map[string]*DockerRunner) map[string]*Pool {
	var pools = make(map[string]*Pool, 0)
	for i := range config.Get("pools").([]interface{}) {
		runnerTypeName := config.GetString(fmt.Sprintf("pools.%d.runner_type", i))
		if _, ok := runners[runnerTypeName]; ok {
			p := Pool{
				Name:       config.GetString(fmt.Sprintf("pools.%d.name", i)),
				Max:        config.GetInt(fmt.Sprintf("pools.%d.max", i)),
				RunnerType: runners[runnerTypeName],
			}

			log.Printf("Discovered Pool '%s' with '%d' max runners of type '%s'", p.Name, p.Max, runnerTypeName)
			pools[p.Name] = &p
		} else {
			log.Printf("Runner type '%s' is missing from config.", runnerTypeName)
		}
	}
	return pools
}
