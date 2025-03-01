package main

import (
	"log"
	"os"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/gh"
	"github.com/bombfork/gg-runners/internal/jobs"
	"github.com/bombfork/gg-runners/internal/server"
)

func main() {
	if err := config.Init(); err != nil {
		log.Fatal(err)
	}

	pools := gh.PoolsFromConfig(gh.DockerRunnersFromConfig())
	listenQueueCh := make(chan struct{})
	jobs.Listen(pools, listenQueueCh)

	if err := server.Run(config.GetInt("server.port"), config.GetString("tls.crt_file"), config.GetString("tls.key_file")); err != nil {
		log.Fatalf("Server Error : %v", err)
		os.Exit(1)
	}

	close(listenQueueCh)
	log.Println("Stopped listening to job queue.")
	os.Exit(0)
}
