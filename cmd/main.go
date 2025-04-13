package main

import (
	"log"
	"os"

	"github.com/docker/docker/client"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/docker"
	"github.com/bombfork/gg-runners/internal/jobs"
	"github.com/bombfork/gg-runners/internal/metrics"
	"github.com/bombfork/gg-runners/internal/pools"
	"github.com/bombfork/gg-runners/internal/runners"
	"github.com/bombfork/gg-runners/internal/server"
)

func main() {
	if err := config.Init("."); err != nil {
		log.Fatal(err)
	}

	metrics.Init()

	// Create a new Docker client
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		log.Fatalf("Could not initialize docker client Error : %v", err)
		os.Exit(1)
	}
	dockerCli := docker.DockerClient{Cli: cli}

	log.Println("Reading Pools and Runners from config.")
	runners.InitDockerRunnersFromConfig(&dockerCli)
	pools.InitPoolsFromConfig()

	log.Println("Listening for jobs.")
	listenQueueCh := make(chan struct{})
	jobs.Listen(listenQueueCh)

	if err := server.Run(config.GetInt("server.port"), config.GetString("tls.crt_file"), config.GetString("tls.key_file")); err != nil {
		log.Fatalf("Server Error : %v", err)
		os.Exit(1)
	}

	close(listenQueueCh)
	log.Println("Stopped listening for jobs.")
	os.Exit(0)
}
