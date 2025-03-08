package runners

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/dchest/uniuri"
	"github.com/docker/docker/api/types/container"

	"github.com/bombfork/gg-runners/internal/config"
	"github.com/bombfork/gg-runners/internal/docker"
	"github.com/bombfork/gg-runners/internal/pools"
	"github.com/bombfork/gg-runners/pkg/runner"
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

func (r *DockerRunnerImpl) CreateInRepo(poolName string) error {
	ctx := context.Background()

	pool, found := pools.GetRepoPoolByName(poolName)
	if !found {
		return fmt.Errorf("Couldn't find repo pool named: %s", poolName)
	}

	containerName := fmt.Sprintf("docker-%s", strings.ToLower(uniuri.NewLen(5)))

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", pool.GetOwner()),
			fmt.Sprintf("GH_REPOSITORY=%s", pool.GetRepo()),
			fmt.Sprintf("GH_TOKEN=%s", pool.GetToken()),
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
		return err
	}

	// Start the container
	if err := r.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err
	}

	log.Printf("Container %s started\n", resp.ID)
	go func() {
		statusCode, err := waitForContainer(ctx, r.client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		if err = pool.ScaleDown(); err != nil {
			log.Fatalf("Error scaling down pool %s: %v", pool.GetName(), err)
		}
		log.Printf("Container exited with status code: %d\n", statusCode)
	}()
	return nil
}

func (r *DockerRunnerImpl) CreateInOrg(poolName string) error {
	ctx := context.Background()

	pool, found := pools.GetOrgPoolByName(poolName)
	if !found {
		return fmt.Errorf("Could not find org pool named: %s", poolName)
	}

	// Define the container configuration
	containerConfig := &container.Config{
		Image: r.image,
		Env: []string{
			fmt.Sprintf("GH_OWNER=%s", pool.GetOwner()),
			fmt.Sprintf("GH_TOKEN=%s", pool.GetToken()),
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
		return err
	}

	// Start the container
	if err := r.client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return err
	}

	log.Printf("Container %s started\n", resp.ID)
	go func() {
		statusCode, err := waitForContainer(ctx, r.client, resp.ID)
		if err != nil {
			log.Fatalf("Error waiting for container: %v", err)
		}

		if err = pool.ScaleDown(); err != nil {
			log.Fatalf("Error scaling down pool %s: %v", pool.GetName(), err)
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

func DockerRunnersFromConfig(cli docker.Client) map[string]runner.Runner {
	var runners = make(map[string]runner.Runner, 0)
	runnersCfg, ok := config.Get("runners").([]interface{})
	if ok {
		for i := range runnersCfg {
			r := &DockerRunnerImpl{
				name:   config.GetString(fmt.Sprintf("runners.%d.name", i)),
				image:  config.GetString(fmt.Sprintf("runners.%d.image", i)),
				labels: config.GetStringSlice(fmt.Sprintf("runners.%d.labels", i)),
				client: cli,
			}

			log.Printf("Discovered Docker Runner config '%s', using image '%s' for labels %v", r.name, r.image, r.labels)
			runners[r.name] = r
		}

	}
	return runners
}
