package jobs

import (
	"errors"
	"log"
	"time"

	"github.com/bombfork/gg-runners/internal/pools"
)

func handleDequeuedJob(j Job) error {
	if p := pools.GetOrgPoolForLabels(j.Labels); p != nil {
		if err := p.ScaleUp(); err == nil {
			return nil
		} else {
			log.Printf("%v", err)
		}
	}

	if p := pools.GetRepoPoolForLabels(j.Labels, j.RepositoryName); p != nil {
		if err := p.ScaleUp(); err == nil {
			return nil
		} else {
			log.Printf("%v", err)
		}
	}

	return errors.New("couldn't scale up any pool for this job")
}

func Listen(ch chan struct{}) {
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
						if err := handleDequeuedJob(j); err != nil {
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
