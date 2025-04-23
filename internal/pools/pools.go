package pools

import (
	"fmt"
	"log"
	"slices"
	"sync"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/github"
	"github.com/bombfork/gg-runners/internal/runners"
)

type pools struct {
	pools map[string]Pool
	mu    sync.Mutex
}

var (
	instance *pools
	once     sync.Once
)

func InitPoolsFromConfig() {
	tokenProvider := getTokenProviderFromConfig()
	initRepoPoolsFromConfig(tokenProvider)
	initOrgPoolsFromConfig(tokenProvider)
}

func getTokenProviderFromConfig() github.TokenProvider {
	ghAppId := config.GetInt("github.app_id")
	ghAppInstId := config.GetInt("github.app_installation_id")
	ghAppPrivkeyfile := config.GetString("github.app_private_key_file")
	if ghAppId == 0 || ghAppInstId == 0 || ghAppPrivkeyfile == "" {
		log.Printf("No github app id or installation id or private key file provided. Trying env token provider.")
		return github.NewEnvTokenProvider()
	}
	return github.NewGhAppTokenProvider(ghAppPrivkeyfile, ghAppId, ghAppInstId)
}

func initRepoPoolsFromConfig(tokenProvider github.TokenProvider) {
	repoPoolsCfg := config.Get("repo_pools")
	if repoPoolsCfg == nil {
		log.Printf("No repo pools config found. skipping repo pools setup.")
		return
	}
	for i := range repoPoolsCfg.([]any) {
		runnerTypeName := config.GetString(fmt.Sprintf("repo_pools.%d.runner_type", i))
		if rnr, ok := runners.GetFromName(runnerTypeName); ok {
			p := &PoolImpl{
				name:          config.GetString(fmt.Sprintf("repo_pools.%d.name", i)),
				owner:         config.GetString(fmt.Sprintf("repo_pools.%d.owner", i)),
				repo:          config.GetString(fmt.Sprintf("repo_pools.%d.repo", i)),
				tokenProvider: tokenProvider,
				min:           config.GetInt(fmt.Sprintf("repo_pools.%d.min", i)),
				max:           config.GetInt(fmt.Sprintf("repo_pools.%d.max", i)),
				runnerType:    rnr,
				isOrgPool:     false,
			}

			log.Printf("Discovered RepoPool '%s' with '%d' max runners of type '%s'", p.name, p.max, runnerTypeName)
			if _, alreadyExists := GetPoolByName(p.name); alreadyExists {
				log.Printf("A pool '%s' already exists. Skipping.", p.name)
				continue
			}
			AddPool(p)
			if p.min > 0 {
				log.Printf("Repo pool '%s' is below min size. Scaling up.", p.name)
				if p.min > p.max {
					log.Printf("Repo pool '%s' min size is greater than max size. Scaling up to max size.", p.name)
					p.min = p.max
				}
				for range p.min {
					if err := p.ScaleUp(); err != nil {
						log.Printf("Couldn't scale up repo pool '%s' on initialization. Giving up.", p.name)
						break
					}
				}
			}
		} else {
			log.Printf("Runner type '%s' is missing from config.", runnerTypeName)
		}
	}
}

func initOrgPoolsFromConfig(tokenProvider github.TokenProvider) {
	orgPoolsCfg := config.Get("org_pools")
	if orgPoolsCfg == nil {
		log.Printf("No org pools config found. skipping org pools setup.")
		return
	}
	for i := range orgPoolsCfg.([]any) {
		runnerTypeName := config.GetString(fmt.Sprintf("org_pools.%d.runner_type", i))
		if rnr, ok := runners.GetFromName(runnerTypeName); ok {
			p := &PoolImpl{
				name:          config.GetString(fmt.Sprintf("org_pools.%d.name", i)),
				owner:         config.GetString(fmt.Sprintf("org_pools.%d.owner", i)),
				tokenProvider: tokenProvider,
				min:           config.GetInt(fmt.Sprintf("org_pools.%d.min", i)),
				max:           config.GetInt(fmt.Sprintf("org_pools.%d.max", i)),
				runnerType:    rnr,
				isOrgPool:     true,
			}
			log.Printf("Discovered OrgPool '%s' with '%d' max runners of type '%s'", p.name, p.max, runnerTypeName)
			if _, alreadyExists := GetPoolByName(p.name); alreadyExists {
				log.Printf("A pool '%s' already exists. Skipping.", p.name)
				continue
			}
			AddPool(p)
			if p.min > 0 {
				log.Printf("Org pool '%s' is below min size. Scaling up.", p.name)
				if p.min > p.max {
					log.Printf("Org pool '%s' min size is greater than max size. Scaling up to max size.", p.name)
					p.min = p.max
				}
				for range p.min {
					if err := p.ScaleUp(); err != nil {
						log.Printf("Couldn't scale up org pool '%s' on initialization. Giving up.", p.name)
						break
					}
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

func GetOrgPoolForLabels(labels []string) Pool {
	p := getInstance()
	pool := p.getOrgPoolForLabels(labels)
	log.Printf("Looked for org pool for labels : %v, found : %v", labels, pool)
	return pool
}

func GetRepoPoolForLabels(labels []string, repo string) Pool {
	p := getInstance()
	pool := p.getRepoPoolForLabels(labels, repo)
	log.Printf("Looked for repo pool for labels : %v and repo : %v, found : %v", labels, repo, pool)
	return pool
}

func AddPool(p Pool) {
	pools := getInstance()
	pools.addPool(p)
	log.Printf("Added a pool : %v", p)
}

func GetPoolByName(n string) (Pool, bool) {
	p := getInstance()
	pool, exists := p.getPoolByName(n)
	return pool, exists
}

func getInstance() *pools {
	once.Do(func() {
		instance = &pools{
			pools: make(map[string]Pool, 0),
		}
	})
	return instance
}

func (pools *pools) addPool(p Pool) {
	pools.mu.Lock()
	defer pools.mu.Unlock()
	pools.pools[p.GetName()] = p
}

func (p *pools) getPoolByName(n string) (Pool, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pool, exists := p.pools[n]
	return pool, exists
}

func (p *pools) getOrgPoolForLabels(labels []string) Pool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, op := range p.pools {
		if !op.IsOrgPool() {
			continue
		}
		log.Printf("Checking org pool %s for labels %v", op.GetName(), labels)
		for _, l := range labels {
			if poolHasLabel := slices.Contains(op.GetRunnerType().GetLabels(), l); poolHasLabel {
				return op
			}
		}
	}
	return nil
}

func (p *pools) getRepoPoolForLabels(labels []string, repo string) Pool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, rp := range p.pools {
		if rp.IsOrgPool() {
			continue
		}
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
	return len(p.pools)
}
