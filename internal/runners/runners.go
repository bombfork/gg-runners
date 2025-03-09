package runners

import (
	"fmt"
	"log"
	"sync"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/docker"
	"github.com/bombfork/gg-runners/pkg/runner"
)

type runners struct {
	runners map[string]runner.Runner
	mu      sync.Mutex
}

var (
	instance *runners
	once     sync.Once
)

func InitDockerRunnersFromConfig(cli docker.Client) {
	runnersCfg := config.Get("runners")
	if runnersCfg == nil {
		return
	}

	for i := range runnersCfg.([]interface{}) {
		r := &DockerRunnerImpl{
			name:   config.GetString(fmt.Sprintf("runners.%d.name", i)),
			image:  config.GetString(fmt.Sprintf("runners.%d.image", i)),
			labels: config.GetStringSlice(fmt.Sprintf("runners.%d.labels", i)),
			client: cli,
		}
		log.Printf("Discovered Docker Runner config '%s', using image '%s' for labels %v", r.name, r.image, r.labels)
		AddRunner(r)
	}
}

func Len() int {
	p := getInstance()
	return p.len()
}

func AddRunner(rnr runner.Runner) {
	r := getInstance()
	r.addRunner(rnr)
	log.Printf("Added a runner : %v", rnr)
}

func GetFromName(n string) (runner.Runner, bool) {
	r := getInstance()
	rnr, ok := r.getFromName(n)
	log.Printf("Got runner from name '%s': %v | %v", n, ok, rnr)
	return rnr, ok
}

func getInstance() *runners {
	once.Do(func() {
		instance = &runners{
			runners: make(map[string]runner.Runner, 0),
		}
	})
	return instance
}

func (r *runners) addRunner(rnr runner.Runner) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runners[rnr.GetName()] = rnr
}

func (r *runners) getFromName(n string) (runner.Runner, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rnr, ok := r.runners[n]
	return rnr, ok
}

func (r *runners) len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.runners)
}
