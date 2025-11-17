// Package glimmy provides the public API for the Glimmy homelab management tool
//
// This package exposes the core functionality that can be used by external apps
package glimmy

import (
	"context"
	"time"

	"github.com/zephyrdassouli/glimmy/internal/container"
	"github.com/zephyrdassouli/glimmy/internal/services"
	"github.com/zephyrdassouli/glimmy/internal/system"
)

// Client provides a high-level API for interacting with Glimmy
type Client struct {
	containerManager *container.Manager
	serviceManager   *services.Manager
	systemManager    *system.Manager
}

// NewClient creates a new Glimmy client instance
func NewClient(templatesDir string) *Client {
	return &Client{
		containerManager: container.NewManager(),
		serviceManager:   services.NewManager(templatesDir),
		systemManager:    system.NewManager(),
	}
}

// Container operations

// ListContainers returns a list of all containers
func (c *Client) ListContainers(ctx context.Context, all bool) ([]container.Container, error) {
	return c.containerManager.List(ctx, all)
}

// RunContainer starts a new container with the given configuration
func (c *Client) RunContainer(ctx context.Context, config container.RunConfig) error {
	return c.containerManager.Run(ctx, config)
}

// StopContainer stops a running container
func (c *Client) StopContainer(ctx context.Context, nameOrID string) error {
	return c.containerManager.Stop(ctx, nameOrID)
}

// RemoveContainer removes a container
func (c *Client) RemoveContainer(ctx context.Context, nameOrID string, force bool) error {
	return c.containerManager.Remove(ctx, nameOrID, force)
}

// Service template operations

// LoadServiceTemplates loads all service templates
func (c *Client) LoadServiceTemplates() error {
	return c.serviceManager.LoadTemplates()
}

// ListServiceTemplates returns all available service templates
func (c *Client) ListServiceTemplates() []*services.Template {
	return c.serviceManager.ListTemplates()
}

// GetServiceTemplate returns a specific service template by name
func (c *Client) GetServiceTemplate(name string) (*services.Template, error) {
	return c.serviceManager.GetTemplate(name)
}

// System information

// GetSystemInfo returns comprehensive system information
func (c *Client) GetSystemInfo() (*system.Info, error) {
	return c.systemManager.GetInfo()
}

// Utility functions

// IsContainerRuntimeAvailable checks if the container runtime is available
func (c *Client) IsContainerRuntimeAvailable() bool {
	return c.containerManager.IsAvailable()
}

// GetContainerRuntime returns the name of the container runtime being used
func (c *Client) GetContainerRuntime() string {
	return c.containerManager.GetRuntime()
}

// Common types re-exported for convenience

// Container represents a container instance
type Container = container.Container

// RunConfig holds configuration for running a container
type RunConfig = container.RunConfig

// Template represents a service template
type Template = services.Template

// SystemInfo represents system information
type SystemInfo = system.Info

// MemoryInfo represents memory usage information
type MemoryInfo = system.MemoryInfo

// Utility functions

// FormatBytes formats bytes into human-readable format
func FormatBytes(bytes uint64) string {
	return system.FormatBytes(bytes)
}

// FormatDuration formats duration into human-readable format
func FormatDuration(d time.Duration) string {
	return system.FormatDuration(d)
}
