package jobs

import (
	"errors"
	"log"
	"time"

	"github.com/bombfork/gg-runners/internal/gh"
)

func getJobRepoPools(j Job, pools map[string]*gh.RepoPool) []*gh.RepoPool {
	var res []*gh.RepoPool
	for _, p := range pools {
		if p.Repo == j.RepositoryName {
			res = append(res, p)
		}
	}
	return res
}

func handleDequeuedJob(j Job, repoPools map[string]*gh.RepoPool) error {
	pools := getJobRepoPools(j, repoPools)
	for _, p := range pools {
		err := p.ScaleUp()
		if err == nil {
			return nil
		} else {
			log.Printf("%v\n", err)
		}
	}
	return errors.New("Couldn't scale up any pool for this job")
}

func Listen(pools map[string]*gh.RepoPool, ch chan struct{}) {

	go func() {
		for {
			select {
			case <-ch:
				return
			default:
				time.Sleep(1 * time.Second)
				hasMoreJobs := true
				for hasMoreJobs {
					j, ok := Dequeue()
					if ok {
						if err := handleDequeuedJob(j, pools); err != nil {
							Enqueue(j)
							time.Sleep(1 * time.Second)
						}
					} else {
						hasMoreJobs = false
					}
				}
			}
		}
	}()
}
