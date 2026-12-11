//go:build integration

package main

import (
	"context"
	"fmt"
	"io"
	"net/netip"
	"os"
	"slices"
	"strings"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

type simpleDockerContainer struct {
	client      *client.Client
	ctx         context.Context
	imageName   string
	exposedPort string
	containerID string
	hostname    string
	port        string
}

func getDockerObjects() (*client.Client, context.Context, error) {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, nil, err
	}
	return cli, ctx, nil
}

func (dc *simpleDockerContainer) initialize(imageName string, exposedPort string) error {
	dc.exposedPort = exposedPort
	// A trailing colon is a tag only when it is not a registry host:port (no '/' after it).
	if i := strings.LastIndex(imageName, ":"); i < 0 || strings.Contains(imageName[i+1:], "/") {
		dc.imageName = imageName + ":latest"
	} else {
		dc.imageName = imageName
	}
	cli, ctx, err := getDockerObjects()
	if err != nil {
		return err
	}
	dc.client, dc.ctx = cli, ctx
	if _, err := dc.startContainer(); err != nil {
		_ = dc.client.Close()
		dc.client = nil
		return err
	}
	if _, _, err := dc.getContainerNetworkInfo(); err != nil {
		_ = dc.stopContainer()
		_ = dc.client.Close()
		dc.client = nil
		return err
	}
	return nil
}

func (dc *simpleDockerContainer) getImage() error {
	out, err := dc.client.ImageList(dc.ctx, client.ImageListOptions{})
	if err != nil {
		return err
	}

	for _, o := range out.Items {
		if slices.Contains(o.RepoTags, dc.imageName) {
			// Already present locally; a pull (by digest or name) would be a no-op.
			return nil
		}
	}

	fmt.Printf("Image %s not found locally, pulling\n", dc.imageName)
	reader, err := dc.client.ImagePull(dc.ctx, dc.imageName, client.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer reader.Close()
	_, _ = io.Copy(os.Stdout, reader)
	return nil
}

func (dc *simpleDockerContainer) startContainer() (string, error) {
	if dc.containerID == "" {
		if err := dc.getImage(); err != nil {
			return "", err
		}

		// network has no ParsePortSpecs equivalent; the only spec used is a bare port,
		// which ParsePort defaults to /tcp, bound to all interfaces with a random host port.
		p, err := network.ParsePort(dc.exposedPort)
		if err != nil {
			return "", err
		}

		config := &container.Config{
			Image:        dc.imageName,
			ExposedPorts: network.PortSet{p: {}},
		}

		hostConfig := &container.HostConfig{
			PortBindings: network.PortMap{p: {{HostIP: netip.IPv4Unspecified(), HostPort: ""}}},
		}

		// Omit Name so Docker generates a unique one; cleanup keys off containerID.
		resp, err := dc.client.ContainerCreate(dc.ctx, client.ContainerCreateOptions{
			Config:     config,
			HostConfig: hostConfig,
		})
		if err != nil {
			return "", err
		}

		if _, err := dc.client.ContainerStart(dc.ctx, resp.ID, client.ContainerStartOptions{}); err != nil {
			_, _ = dc.client.ContainerRemove(dc.ctx, resp.ID, client.ContainerRemoveOptions{Force: true})
			return "", err
		}

		dc.containerID = resp.ID
	}
	return dc.containerID, nil
}

func (dc *simpleDockerContainer) getContainerNetworkInfo() (string, string, error) {
	if dc.hostname == "" && dc.port == "" {
		var hostname, port string
		json, err := dc.client.ContainerInspect(dc.ctx, dc.containerID, client.ContainerInspectOptions{})
		if err != nil {
			return "", "", err
		}
		ports := json.Container.NetworkSettings.Ports
		if len(ports) != 1 {
			return "", "", fmt.Errorf("expected exactly 1 mapped port, got %d", len(ports))
		}
		for _, v := range ports {
			fmt.Printf("Network info %+v\n", v)
			if len(v) > 0 && v[0].HostIP.IsValid() && v[0].HostPort != "" {
				hostname, port = v[0].HostIP.String(), v[0].HostPort
			}
		}
		if hostname == "" || port == "" {
			return "", "", fmt.Errorf("mapped port has no valid host binding")
		}

		dc.hostname, dc.port = hostname, port
	}
	return dc.hostname, dc.port, nil
}

func (dc *simpleDockerContainer) stopContainer() error {
	if _, err := dc.client.ContainerStop(dc.ctx, dc.containerID, client.ContainerStopOptions{}); err != nil {
		return err
	}
	if _, err := dc.client.ContainerRemove(dc.ctx, dc.containerID, client.ContainerRemoveOptions{}); err != nil {
		return err
	}

	dc.hostname, dc.port, dc.containerID = "", "", ""
	return nil
}
