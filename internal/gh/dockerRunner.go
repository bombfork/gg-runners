package gh

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"

	"github.com/bombfork/gg-runners/internal/config"
)

type DockerRunner struct {
	Name   string
	Labels []string
	Image  string
}

func (r *DockerRunner) Create(pool *Pool, owner, repo, token string) error {
	ctx := context.Background()

	// Create a new Docker client
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.Image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", owner),
			fmt.Sprintf("GH_REPOSITORY=%s", repo),
			fmt.Sprintf("GH_TOKEN=%s", token),
			fmt.Sprintf("GH_LABELS=%s", strings.Join(r.Labels, ",")),
		},
		Cmd: []string{"/entrypoint.sh"},
	}

	// Create the host configuration
	hostConfig := &container.HostConfig{
		AutoRemove: true,
	}

	// Create the container
	resp, err := cli.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return err
	}

	// Start the container
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err
	}

	log.Printf("Container %s started\n", resp.ID)
	go func() {
		statusCode, err := waitForContainer(ctx, cli, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		if err = pool.ScaleDown(); err != nil {
			log.Fatalf("Error scaling down pool %s : %v", pool.Name, err)
		}
		log.Printf("Container exited with status code: %d\n", statusCode)
	}()
	return nil
}

func waitForContainer(ctx context.Context, cli *client.Client, containerID string) (int64, error) {
	statusCh, errCh := cli.ContainerWait(ctx, containerID, container.WaitConditionRemoved)
	select {
	case err := <-errCh:
		if err != nil {
			return 0, err
		}
	case status := <-statusCh:
		return status.StatusCode, nil
	}
	return 0, nil
}

func DockerRunnersFromConfig() map[string]*DockerRunner {
	var runners = make(map[string]*DockerRunner, 0)
	for i := range config.Get("runners").([]interface{}) {
		r := DockerRunner{
			Name:   config.GetString(fmt.Sprintf("runners.%d.name", i)),
			Image:  config.GetString(fmt.Sprintf("runners.%d.image", i)),
			Labels: config.GetStringSlice(fmt.Sprintf("runners.%d.labels", i)),
		}

		log.Printf("Discovered Docker Runner config '%s', using image '%s' for labels %v", r.Name, r.Image, r.Labels)
		runners[r.Name] = &r
	}
	return runners
}
