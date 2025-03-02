package gh

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/dchest/uniuri"
	"github.com/docker/docker/api/types/container"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/docker"
)

type DockerRunner struct {
	Name   string
	Labels []string
	Image  string
	Client docker.Client
}

func (r *DockerRunner) CreateInRepo(pool *RepoPool) error {
	ctx := context.Background()

	containerName := fmt.Sprintf("docker-%s", strings.ToLower(uniuri.NewLen(5)))

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.Image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", pool.Owner),
			fmt.Sprintf("GH_REPOSITORY=%s", pool.Repo),
			fmt.Sprintf("GH_TOKEN=%s", pool.Token),
			fmt.Sprintf("GH_LABELS=%s", strings.Join(r.Labels, ",")),
			fmt.Sprintf("RUNNER_NAME=%s", containerName),
		},
		Cmd: []string{"/entrypoint.sh"},
	}

	// Create the host configuration
	hostConfig := &container.HostConfig{
		AutoRemove: true,
	}

	// Create the container
	resp, err := r.Client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, containerName)
	if err != nil {
		return err
	}

	// Start the container
	if err := r.Client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err
	}

	log.Printf("Container %s started\n", resp.ID)
	go func() {
		statusCode, err := waitForContainer(ctx, r.Client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		if err = pool.ScaleDown(); err != nil {
			log.Fatalf("Error scaling down pool %s: %v", pool.Name, err)
		}
		log.Printf("Container exited with status code: %d\n", statusCode)
	}()
	return nil
}

func (r *DockerRunner) CreateInOrg(pool *OrgPool) error {
	ctx := context.Background()

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.Image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", pool.Owner),
			fmt.Sprintf("GH_TOKEN=%s", pool.Token),
			fmt.Sprintf("GH_LABELS=%s", strings.Join(r.Labels, ",")),
		},
		Cmd: []string{"/entrypoint.sh"},
	}

	// Create the host configuration
	hostConfig := &container.HostConfig{
		AutoRemove: true,
	}

	// Create the container
	resp, err := r.Client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return err
	}

	// Start the container
	if err := r.Client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err
	}

	log.Printf("Container %s started\n", resp.ID)
	go func() {
		statusCode, err := waitForContainer(ctx, r.Client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		if err = pool.ScaleDown(); err != nil {
			log.Fatalf("Error scaling down pool %s: %v", pool.Name, err)
		}
		log.Printf("Container exited with status code: %d\n", statusCode)
	}()
	return nil
}

func waitForContainer(ctx context.Context, cli docker.Client, containerID string) (int64, error) {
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

func DockerRunnersFromConfig(cli docker.Client) map[string]*DockerRunner {
	var runners = make(map[string]*DockerRunner, 0)
	runnersCfg, ok := config.Get("runners").([]interface{})
	if ok {
		for i := range runnersCfg {
			r := DockerRunner{
				Name:   config.GetString(fmt.Sprintf("runners.%d.name", i)),
				Image:  config.GetString(fmt.Sprintf("runners.%d.image", i)),
				Labels: config.GetStringSlice(fmt.Sprintf("runners.%d.labels", i)),
				Client: cli,
			}

			log.Printf("Discovered Docker Runner config '%s', using image '%s' for labels %v", r.Name, r.Image, r.Labels)
			runners[r.Name] = &r
		}

	}
	return runners
}
