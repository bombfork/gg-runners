package gh

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gg-runners/internal/config"
)

type OrgPool struct {
	Name       string
	Owner      string
	RunnerType Runner
	Current    int
	Token      string
	Min        int
	Max        int
	mu         sync.Mutex
}

func (p *OrgPool) ScaleUp() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Current >= p.Max {
		log.Printf("Cannot scale up org pool '%s' because it has no room left. (%d/%d)", p.Name, p.Current, p.Max)
		return fmt.Errorf("Pool %s is at max capacity and cannot scale up.", p.Name)
	}
	if err := p.RunnerType.CreateInOrg(p); err != nil {
		log.Printf("Org pool %s couldn't scale up : %v", p.Name, err)
		return err
	}
	p.Current += 1
	log.Printf("Scaled up org pool %s. (%d/%d)", p.Name, p.Current, p.Max)
	return nil
}

func (p *OrgPool) ScaleDown() error {
	p.mu.Lock()
	if p.Current == 0 {
		log.Printf("Cannot scale down org pool '%s' because it is currently empty. (%d/%d)", p.Name, p.Current, p.Max)
		return nil
	}
	p.Current -= 1
	p.mu.Unlock()
	if p.Current < p.Min {
		if err := p.ScaleUp(); err != nil {
			return err
		}
	}
	log.Printf("Scaled down org pool %s. (%d/%d)", p.Name, p.Current, p.Max)
	return nil
}

func OrgPoolsFromConfig(runners map[string]*DockerRunner) map[string]*OrgPool {
	var pools = make(map[string]*OrgPool, 0)
	for i := range config.Get("org_pools").([]interface{}) {
		runnerTypeName := config.GetString(fmt.Sprintf("org_pools.%d.runner_type", i))
		if _, ok := runners[runnerTypeName]; ok {
			p := OrgPool{
				Name:       config.GetString(fmt.Sprintf("org_pools.%d.name", i)),
				Owner:      config.GetString(fmt.Sprintf("org_pools.%d.owner", i)),
				Token:      config.GetString("github.token"),
				Min:        config.GetInt(fmt.Sprintf("org_pools.%d.min", i)),
				Max:        config.GetInt(fmt.Sprintf("org_pools.%d.max", i)),
				RunnerType: runners[runnerTypeName],
			}
			log.Printf("Discovered OrgPool '%s' with '%d' max runners of type '%s'", p.Name, p.Max, runnerTypeName)
			needsScaleUp := true
			for needsScaleUp {
				if p.Current < p.Min {
					if err := p.ScaleUp(); err != nil {
						log.Printf("Couldn't scale up org pool '%s' on initialization. Giving up.", p.Name)
						needsScaleUp = false
					}
				} else {
					needsScaleUp = false
				}
			}
			pools[p.Name] = &p
		} else {
			log.Printf("Runner type '%s' is missing from config.", runnerTypeName)
		}
	}
	return pools
}
