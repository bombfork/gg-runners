package runners

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/dchest/uniuri"
	"github.com/docker/docker/api/types/container"

	"github.com/bombfork/gg-runners/internal/docker"
)

type DockerRunnerImpl struct {
	name   string
	labels []string
	image  string
	client docker.Client
}

func (r *DockerRunnerImpl) GetName() string {
	return r.name
}

func (r *DockerRunnerImpl) GetLabels() []string {
	return r.labels
}

func (r *DockerRunnerImpl) GetImage() string {
	return r.image
}

func (r *DockerRunnerImpl) CreateInRepo(owner, repo, token string) (error, func()) {
	ctx := context.Background()

	containerName := fmt.Sprintf("docker-%s", strings.ToLower(uniuri.NewLen(5)))

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", owner),
			fmt.Sprintf("GH_REPOSITORY=%s", repo),
			fmt.Sprintf("GH_TOKEN=%s", token),
			fmt.Sprintf("GH_LABELS=%s", strings.Join(r.labels, ",")),
			fmt.Sprintf("RUNNER_NAME=%s", containerName),
		},
		Cmd: []string{"/entrypoint.sh"},
	}

	// Create the host configuration
	hostConfig := &container.HostConfig{
		AutoRemove: true,
	}

	// Create the container
	resp, err := r.client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, containerName)
	if err != nil {
		return err, nil
	}

	// Start the container
	if err := r.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err, nil
	}

	log.Printf("Container %s started\n", resp.ID)
	return nil, func() {
		statusCode, err := waitForContainer(ctx, r.client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}
		log.Printf("Container exited with status code: %d\n", statusCode)
	}
}

func (r *DockerRunnerImpl) CreateInOrg(owner, token string) (error, func()) {
	ctx := context.Background()

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", owner),
			fmt.Sprintf("GH_TOKEN=%s", token),
			fmt.Sprintf("GH_LABELS=%s", strings.Join(r.labels, ",")),
		},
		Cmd: []string{"/entrypoint.sh"},
	}

	// Create the host configuration
	hostConfig := &container.HostConfig{
		AutoRemove: true,
	}

	// Create the container
	resp, err := r.client.ContainerCreate(ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return err, nil
	}

	// Start the container
	if err := r.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err, nil
	}

	log.Printf("Container %s started\n", resp.ID)
	return nil, func() {
		statusCode, err := waitForContainer(ctx, r.client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		log.Printf("Container exited with status code: %d\n", statusCode)
	}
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
