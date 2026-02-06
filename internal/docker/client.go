package docker

import (
	"context"
	"fmt"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

// ContainerInfo simplified struct for TUI
type ContainerInfo struct {
	ID     string
	Name   string
	Image  string
	Status string // "running", "exited", etc.
	State  string // detailed state like "Up 2 hours"
	Ports  string
}

// DockerClient interface for dependency injection
type DockerClient interface {
	ListContainers() ([]ContainerInfo, error)
	Ping() error
}

type Client struct {
	cli *client.Client
}

// Check if Client implements DockerClient
var _ DockerClient = (*Client)(nil)

func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}
	return &Client{cli: cli}, nil
}

func (c *Client) ListContainers() ([]ContainerInfo, error) {
	containers, err := c.cli.ContainerList(context.Background(), types.ContainerListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
	}

	var result []ContainerInfo
	for _, container := range containers {
		name := ""
		if len(container.Names) > 0 {
			name = strings.TrimPrefix(container.Names[0], "/")
		}
		
		ports := ""
		if len(container.Ports) > 0 {
			p := container.Ports[0]
			if p.PublicPort != 0 {
				ports = fmt.Sprintf("%d:%d", p.PublicPort, p.PrivatePort)
			} else {
				ports = fmt.Sprintf("%d", p.PrivatePort)
			}
		}

		result = append(result, ContainerInfo{
			ID:     container.ID[:12],
			Name:   name,
			Image:  container.Image,
			Status: container.State,
			State:  container.Status,
			Ports:  ports,
		})
	}
	return result, nil
}

func (c *Client) Ping() error {
	_, err := c.cli.Ping(context.Background())
	return err
}

// MockClient for Demo Mode
type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (m *MockClient) ListContainers() ([]ContainerInfo, error) {
	return []ContainerInfo{
		{ID: "a1b2c3d4e5f6", Name: "cyber-nginx", Image: "nginx:latest", Status: "running", State: "Up 2 hours", Ports: "80:80"},
		{ID: "b2c3d4e5f6g7", Name: "database-postgres", Image: "postgres:13", Status: "running", State: "Up 2 hours", Ports: "5432:5432"},
		{ID: "c3d4e5f6g7h8", Name: "redis-cache", Image: "redis:alpine", Status: "exited", State: "Exited (0) 5 minutes ago", Ports: ""},
		{ID: "d4e5f6g7h8i9", Name: "api-gateway", Image: "traefik:v2.5", Status: "running", State: "Up 30 minutes", Ports: "8080:8080"},
		{ID: "e5f6g7h8i9j0", Name: "worker-node", Image: "python:3.9-slim", Status: "running", State: "Up 15 minutes", Ports: ""},
	}, nil
}

func (m *MockClient) Ping() error {
	return nil
}
