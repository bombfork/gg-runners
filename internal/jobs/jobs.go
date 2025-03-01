package jobs

import (
	"time"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/gh"
)

func Listen(pools map[string]*gh.Pool, ch chan struct{}) {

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
						if err := pools["docker"].ScaleUp(config.GetString("github.owner"), j.RepositoryName, config.GetString("github.token")); err != nil {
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
