package pools

import (
	"fmt"
	"log"
	"slices"
	"sync"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/pkg/runner"
)

type pools struct {
	repoPools map[string]RepoPool
	orgPools  map[string]OrgPool
	mu        sync.Mutex
}

var instance *pools

var once sync.Once

func InitPoolsFromConfig(runners map[string]runner.Runner) {
	initOrgPoolsFromConfig(runners)
	initRepoPoolsFromConfig(runners)
}

func initRepoPoolsFromConfig(runners map[string]runner.Runner) {
	repoPoolsCfg := config.Get("repo_pools")
	if repoPoolsCfg == nil {
		log.Printf("No repo pools config found. skipping repo pools setup.")
		return
	}
	for i := range repoPoolsCfg.([]interface{}) {
		runnerTypeName := config.GetString(fmt.Sprintf("repo_pools.%d.runner_type", i))
		if _, ok := runners[runnerTypeName]; ok {
			p := &RepoPoolImpl{
				name:       config.GetString(fmt.Sprintf("repo_pools.%d.name", i)),
				owner:      config.GetString(fmt.Sprintf("repo_pools.%d.owner", i)),
				repo:       config.GetString(fmt.Sprintf("repo_pools.%d.repo", i)),
				token:      config.GetString("github.token"),
				min:        config.GetInt(fmt.Sprintf("repo_pools.%d.min", i)),
				max:        config.GetInt(fmt.Sprintf("repo_pools.%d.max", i)),
				runnerType: runners[runnerTypeName],
			}

			log.Printf("Discovered RepoPool '%s' with '%d' max runners of type '%s'", p.name, p.max, runnerTypeName)
			needsScaleUp := true
			for needsScaleUp {
				if p.current < p.min {
					if err := p.ScaleUp(); err != nil {
						log.Printf("Couldn't scale up org pool '%s' on initialization. Giving up.", p.name)
						needsScaleUp = false
					}
				} else {
					needsScaleUp = false
				}
			}
			AddRepoPool(p)
		} else {
			log.Printf("Runner type '%s' is missing from config.", runnerTypeName)
		}
	}
}

func initOrgPoolsFromConfig(runners map[string]runner.Runner) {
	orgPoolsCfg := config.Get("org_pools")
	if orgPoolsCfg == nil {
		log.Printf("No org pools config found. skipping org pools setup.")
		return
	}
	for i := range orgPoolsCfg.([]interface{}) {
		runnerTypeName := config.GetString(fmt.Sprintf("org_pools.%d.runner_type", i))
		if _, ok := runners[runnerTypeName]; ok {
			p := &OrgPoolImpl{
				name:       config.GetString(fmt.Sprintf("org_pools.%d.name", i)),
				owner:      config.GetString(fmt.Sprintf("org_pools.%d.owner", i)),
				token:      config.GetString("github.token"),
				min:        config.GetInt(fmt.Sprintf("org_pools.%d.min", i)),
				max:        config.GetInt(fmt.Sprintf("org_pools.%d.max", i)),
				runnerType: runners[runnerTypeName],
			}
			log.Printf("Discovered OrgPool '%s' with '%d' max runners of type '%s'", p.name, p.max, runnerTypeName)
			AddOrgPool(p)
			needsScaleUp := true
			for needsScaleUp {
				if p.current < p.min {
					if err := p.ScaleUp(); err != nil {
						log.Printf("Couldn't scale up org pool '%s' on initialization. Giving up.", p.name)
						needsScaleUp = false
					}
				} else {
					needsScaleUp = false
				}
			}
		} else {
			log.Printf("Runner type '%s' is missing from config.", runnerTypeName)
		}
	}
}

func Len() int {
	p := getInstance()
	return p.len()
}

func GetOrgPoolForLabels(labels []string) OrgPool {
	p := getInstance()
	pool := p.getOrgPoolForLabels(labels)
	log.Printf("Looked for org pool for labels : %v, found : %v", labels, pool)
	return pool
}

func GetRepoPoolForLabels(labels []string, repo string) RepoPool {
	p := getInstance()
	pool := p.getRepoPoolForLabels(labels, repo)
	log.Printf("Looked for repo pool for labels : %v and repo : %v, found : %v", labels, repo, pool)
	return pool
}

func AddRepoPool(rp RepoPool) {
	p := getInstance()
	p.addRepoPool(rp)
	log.Printf("Added a repo pool : %v", rp)
}

func AddOrgPool(op OrgPool) {
	p := getInstance()
	p.addOrgPool(op)
	log.Printf("Added a org pool : %v", op)
}

func GetRepoPoolByName(n string) (RepoPool, bool) {
	p := getInstance()
	pool, ok := p.getRepoPoolByName(n)
	log.Printf("Got repo pool from name : %v | %v", ok, pool)
	return pool, ok
}

func GetOrgPoolByName(n string) (OrgPool, bool) {
	p := getInstance()
	pool, ok := p.getOrgPoolByName(n)
	log.Printf("Got org pool from name : %v | %v", ok, pool)
	return pool, ok
}

func getInstance() *pools {
	once.Do(func() {
		instance = &pools{
			repoPools: make(map[string]RepoPool, 0),
			orgPools:  make(map[string]OrgPool, 0),
		}
	})
	return instance
}

func (p *pools) addRepoPool(rp RepoPool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.repoPools[rp.GetName()] = rp
}

func (p *pools) addOrgPool(op OrgPool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.orgPools[op.GetName()] = op
}

func (p *pools) getRepoPoolByName(n string) (RepoPool, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pool, ok := p.repoPools[n]
	return pool, ok
}

func (p *pools) getOrgPoolByName(n string) (OrgPool, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pool, ok := p.orgPools[n]
	return pool, ok
}

func (p *pools) getOrgPoolForLabels(labels []string) OrgPool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, op := range p.orgPools {
		poolHasLabel := false
		for _, l := range labels {
			poolHasLabel = slices.Contains(op.GetRunnerType().GetLabels(), l)
		}
		if poolHasLabel {
			return op
		}
	}
	return nil
}

func (p *pools) getRepoPoolForLabels(labels []string, repo string) RepoPool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, rp := range p.repoPools {
		if rp.GetRepo() != repo {
			continue
		}
		poolHasLabel := false
		for _, l := range labels {
			poolHasLabel = slices.Contains(rp.GetRunnerType().GetLabels(), l)
		}
		if poolHasLabel {
			return rp
		}
	}
	return nil
}

func (p *pools) len() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.orgPools) + len(p.repoPools)
}
