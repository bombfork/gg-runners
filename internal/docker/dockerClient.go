package docker

import (
	"context"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

type DockerClient struct {
	Cli *client.Client
}

func (c *DockerClient) ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *ocispec.Platform, containerName string) (container.CreateResponse, error) {
	return c.Cli.ContainerCreate(ctx, config, hostConfig, networkingConfig, platform, containerName)
}

func (c *DockerClient) ContainerStart(ctx context.Context, containerId string, options container.StartOptions) error {
	return c.Cli.ContainerStart(ctx, containerId, options)
}

func (c *DockerClient) ContainerWait(ctx context.Context, containerID string, condition container.WaitCondition) (<-chan container.WaitResponse, <-chan error) {
	return c.Cli.ContainerWait(ctx, containerID, condition)
}
