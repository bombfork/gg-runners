package main

import (
	"log"
	"os"
	"time"

	"github.com/thomasnemer/gg-runners/internal/config"
	"github.com/thomasnemer/gg-runners/internal/gh"
	"github.com/thomasnemer/gg-runners/internal/jobs"
	"github.com/thomasnemer/gg-runners/internal/server"
)

func main() {
	if err := config.Init(); err != nil {
		log.Fatal(err)
	}

	r := gh.DockerRunner{
		Image: "docker-runner-amd64-ubuntu24",
		Labels: []string{
			"docker",
		},
	}

	p := gh.Pool{
		Name:       "docker",
		Max:        3,
		RunnerType: &r,
	}

	listenQueueCh := make(chan struct{})

	go func() {
		for {
			select {
			case <-listenQueueCh:
				return
			default:
				time.Sleep(1 * time.Second)
				hasMoreJobs := true
				for hasMoreJobs {
					j, ok := jobs.Dequeue()
					if ok {
						if err := p.ScaleUp(config.GetString("org_owner"), j.RepositoryName, config.GetString("github_token")); err != nil {
							jobs.Enqueue(j)
							time.Sleep(1 * time.Second)
						}
					} else {
						hasMoreJobs = false
					}
				}
			}
		}
	}()

	if err := server.Run(config.GetInt("server.port"), config.GetString("tls.crt_file"), config.GetString("tls.key_file")); err != nil {
		log.Fatalf("Server Error : %v", err)
		os.Exit(1)
	}

	close(listenQueueCh)
	log.Println("Stopped listening to job queue.")
	os.Exit(0)
}
