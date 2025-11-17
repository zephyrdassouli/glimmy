// Package services provides deployment functionality for service templates with dependency handling
package services

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/zephyrdassouli/glimmy/internal/container"
)

// ProgressCallback is called during deployment with progress updates
type ProgressCallback func(step string, progress float64)

// Deployer handles multi-container service deployments with dependency resolution
type Deployer struct {
	containerManager *container.Manager
	serviceManager   *Manager
}

// NewDeployer creates a new service deployer
func NewDeployer(containerManager *container.Manager, serviceManager *Manager) *Deployer {
	return &Deployer{
		containerManager: containerManager,
		serviceManager:   serviceManager,
	}
}

// DeployServiceWithProgress deploys a service and all its dependencies
func (d *Deployer) DeployService(ctx context.Context, serviceName string) error {
	template, err := d.serviceManager.GetTemplate(serviceName)
	if err != nil {
		return fmt.Errorf("failed to get template %s: %w", serviceName, err)
	}

	// Create network
	networkName := fmt.Sprintf("glimmy-%s-network", serviceName)
	if err := d.ensureNetwork(ctx, networkName); err != nil {
		return fmt.Errorf("failed to ensure network: %w", err)
	}

	// Deploy dependencies first
	for _, dependency := range template.DependsOn {
		if err := d.deployDependency(ctx, dependency, networkName); err != nil {
			return fmt.Errorf("failed to deploy dependency %s: %w", dependency, err)
		}
	}

	// Deploy main service
	if err := d.deployContainer(ctx, template, networkName); err != nil {
		return fmt.Errorf("failed to deploy main service: %w", err)
	}

	return nil
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// deployDependency deploys a single dependency
func (d *Deployer) deployDependency(ctx context.Context, dependencyName, networkName string) error {
	// Check if dependency container already exists and is running
	containerName := fmt.Sprintf("glimmy-%s", dependencyName)
	exists, err := d.containerManager.ContainerExists(ctx, containerName)
	if err != nil {
		return fmt.Errorf("failed to check if dependency container exists: %w", err)
	}

	if exists {
		// Container exists, check if it's running
		containers, err := d.containerManager.List(ctx, false) // Only running containers
		if err != nil {
			return fmt.Errorf("failed to list running containers: %w", err)
		}

		for _, cont := range containers {
			if cont.Name == containerName {
				// Container is already running, skip deployment
				return nil
			}
		}

		// Container exists but not running, remove it and recreate
		if err := d.containerManager.Remove(ctx, containerName, true); err != nil {
			return fmt.Errorf("failed to remove stopped dependency container: %w", err)
		}
	}

	// Get dependency template and deploy it
	depTemplate, err := d.serviceManager.GetTemplate(dependencyName)
	if err != nil {
		return fmt.Errorf("dependency template %s not found: %w", dependencyName, err)
	}

	return d.deployContainer(ctx, depTemplate, networkName)
}

// deployContainer deploys a single container
func (d *Deployer) deployContainer(ctx context.Context, template *Template, networkName string) error {
	containerName := fmt.Sprintf("glimmy-%s", template.Name)

	// Special handling for n8n - ensure data directory has correct permissions
	if template.Name == "n8n" {
		if err := d.ensureN8nDataDirectory(); err != nil {
			return fmt.Errorf("failed to setup n8n data directory: %w", err)
		}
	}

	// Check if container already exists and is running
	exists, err := d.containerManager.ContainerExists(ctx, containerName)
	if err != nil {
		return fmt.Errorf("failed to check if container exists: %w", err)
	}

	if exists {
		// Container exists, check if it's running
		containers, err := d.containerManager.List(ctx, false) // Only running containers
		if err != nil {
			return fmt.Errorf("failed to list running containers: %w", err)
		}

		for _, cont := range containers {
			if cont.Name == containerName {
				// Container is already running, skip deployment
				return nil
			}
		}

		// Container exists but not running, remove it and recreate
		if err := d.containerManager.Remove(ctx, containerName, true); err != nil {
			return fmt.Errorf("failed to remove stopped container: %w", err)
		}
	}

	// Build container configuration
	config := container.RunConfig{
		Image:       template.Container.Image + ":" + template.Container.Tag,
		Name:        containerName,
		Detached:    true,
		Environment: template.Environment,
		Networks:    []string{networkName},
	}

	// Add port mappings
	for _, port := range template.Ports {
		portMapping := fmt.Sprintf("%d:%d", port.Host, port.Container)
		config.Ports = append(config.Ports, portMapping)
	}

	// Add volume mappings
	for _, volume := range template.Volumes {
		volumeMapping := fmt.Sprintf("%s:%s", volume.Host, volume.Container)
		config.Volumes = append(config.Volumes, volumeMapping)
	}

	// Add container command if specified (but never for n8n)
	if len(template.Container.Command) > 0 && !strings.Contains(template.Container.Image, "n8nio/n8n") {
		config.Command = template.Container.Command
	}

	// Deploy the container
	return d.containerManager.Run(ctx, config)
}

// ensureNetwork creates a network if it doesn't exist
func (d *Deployer) ensureNetwork(ctx context.Context, networkName string) error {
	exists, err := d.containerManager.NetworkExists(ctx, networkName)
	if err != nil {
		return err
	}

	if !exists {
		return d.containerManager.CreateNetwork(ctx, networkName)
	}

	return nil
}

// ensureN8nDataDirectory creates and sets correct permissions for n8n data directory
func (d *Deployer) ensureN8nDataDirectory() error {
	dataDir := "./n8n/data"

	// Create directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create n8n data directory: %w", err)
	}

	// Set correct ownership (UID 1000 = node user in n8n container)
	cmd := exec.Command("chown", "-R", "1000:1000", dataDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set ownership for n8n data directory: %w", err)
	}

	return nil
}

// ------------
