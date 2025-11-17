// Package container provides container management functionality for Glimmy
//
// This package uses containerd + nerdctl as the container runtime interface (for the moment...)
package container

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/zephyrdassouli/glimmy/internal/config"
)

// Manager handles container operations
type Manager struct {
	runtime string
}

// Container represents a container instance
type Container struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Image   string            `json:"image"`
	Status  string            `json:"status"`
	Ports   []string          `json:"ports"`
	Created time.Time         `json:"created"`
	Labels  map[string]string `json:"labels"`
}

// InspectResult holds minimal inspect details we care about
type InspectResult struct {
	Created time.Time
}

// mountInfo represents a container mount from inspect output
type mountInfo struct {
	Type        string `json:"Type"`        // bind|volume
	Name        string `json:"Name"`        // for named volumes
	Source      string `json:"Source"`      // host path or volume path
	Destination string `json:"Destination"` // container path
}

// NewManager creates a new container manager instance
func NewManager() *Manager {
	// Default to nerdctl if not specified in config
	runtime := "nerdctl"
	if cfg, err := config.Load(); err == nil {
		if strings.TrimSpace(cfg.Container.Runtime) != "" {
			runtime = cfg.Container.Runtime
		}
	}

	// Verify chosen runtime exists and works
	if !isCommandAvailable(runtime) {
		panic(fmt.Sprintf("%s is required but not found in PATH. Please install the runtime.", runtime))
	}
	if !testRuntime(runtime) {
		panic(fmt.Sprintf("%s is available but not working properly. Please check its daemon/service.", runtime))
	}

	return &Manager{runtime: runtime}
}

// testRuntime tests if nerdctl with containerd actually works
func testRuntime(runtime string) bool {
	if runtime != "nerdctl" {
		return false
	}
	cmd := exec.Command(runtime, "version")
	return cmd.Run() == nil
} // isCommandAvailable checks if a command is available in the system PATH
func isCommandAvailable(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// List returns a list of all containers
func (m *Manager) List(ctx context.Context, all bool) ([]Container, error) {
	args := []string{"ps"}
	if all {
		args = append(args, "-a")
	}

	// Use custom format for better parsing
	args = append(args, "--format", "{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}")

	cmd := exec.CommandContext(ctx, m.runtime, args...)
	output, err := cmd.Output()
	if err != nil {
		// If the formatted command fails, try basic ps
		cmd = exec.CommandContext(ctx, m.runtime, "ps")
		output, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("failed to list containers: %w", err)
		}
		// Parse basic ps output
		return m.parseBasicPS(string(output))
	}

	// Parse formatted output (tab-separated)
	return m.parseFormattedOutput(string(output))
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// parseFormattedOutput parses tab-separated output from custom format
func (m *Manager) parseFormattedOutput(output string) ([]Container, error) {
	containers := []Container{}
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Split by tabs for formatted output
		fields := strings.Split(line, "\t")
		if len(fields) >= 3 {
			container := Container{
				Name:    strings.TrimSpace(fields[0]),
				Image:   strings.TrimSpace(fields[1]),
				Status:  strings.TrimSpace(fields[2]),
				Created: time.Now(), // Placeholder
				Labels:  make(map[string]string),
			}
			// Add ports if available
			if len(fields) >= 4 {
				container.Ports = strings.Split(strings.TrimSpace(fields[3]), ", ")
			}
			containers = append(containers, container)
		}
	}

	return containers, nil
}

// parseBasicPS parses basic ps output (space-separated with headers)
func (m *Manager) parseBasicPS(output string) ([]Container, error) {
	containers := []Container{}
	lines := strings.Split(output, "\n")

	// Skip header line and empty lines
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 || line == "" || strings.HasPrefix(line, "CONTAINER") {
			continue
		}

		// Parse the line - this is a basic implementation
		// In a real scenario, you'd want more robust parsing
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			container := Container{
				Name:    getContainerName(fields),
				Image:   getContainerImage(fields),
				Status:  getContainerStatus(fields),
				Created: time.Now(), // Placeholder
				Labels:  make(map[string]string),
			}
			containers = append(containers, container)
		}
	}

	return containers, nil
}

// Helper functions to parse container information
func getContainerName(fields []string) string {
	if len(fields) > 0 {
		return fields[0]
	}
	return "unknown"
}

func getContainerImage(fields []string) string {
	if len(fields) > 1 {
		return fields[1]
	}
	return "unknown"
}

func getContainerStatus(fields []string) string {
	if len(fields) > 2 {
		// Status might be multiple words, so join them
		return strings.Join(fields[2:], " ")
	}
	return "unknown"
}

// ------------

// RunConfig holds configuration for running a container
type RunConfig struct {
	Image       string            // Container image to run
	Name        string            // Container name
	Detached    bool              // Run in detached mode
	Ports       []string          // Port mappings (e.g., "8080:80")
	Environment map[string]string // Environment variables
	Volumes     []string          // Volume mounts (e.g., "/host/path:/container/path")
	Command     []string          // Command and arguments to run
	Networks    []string          // Networks to connect to
}

// Run starts a new container with the given configuration
func (m *Manager) Run(ctx context.Context, config RunConfig) error {
	args := []string{"run"}

	// Add detached mode
	if config.Detached {
		args = append(args, "-d")
	}

	// Add name if specified
	if config.Name != "" {
		args = append(args, "--name", config.Name)
	}

	// Add port mappings
	for _, port := range config.Ports {
		args = append(args, "-p", port)
	}

	// Add environment variables
	for key, value := range config.Environment {
		args = append(args, "-e", fmt.Sprintf("%s=%s", key, value))
	}

	// Add volumes
	for _, volume := range config.Volumes {
		args = append(args, "-v", volume)
	}

	// Add networks
	for _, network := range config.Networks {
		args = append(args, "--network", network)
	}

	// Add the image name
	args = append(args, config.Image)

	// Add command and arguments
	if len(config.Command) > 0 {
		args = append(args, config.Command...)
	}

	cmd := exec.CommandContext(ctx, m.runtime, args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to run container: %w", err)
	}

	return nil
}

// Stop stops a running container
func (m *Manager) Stop(ctx context.Context, nameOrID string) error {
	cmd := exec.CommandContext(ctx, m.runtime, "stop", nameOrID)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stop container %s: %w", nameOrID, err)
	}
	return nil
}

// Remove removes a container
func (m *Manager) Remove(ctx context.Context, nameOrID string, force bool) error {
	args := []string{"rm"}
	if force {
		args = append(args, "-f")
	}
	args = append(args, nameOrID)

	cmd := exec.CommandContext(ctx, m.runtime, args...)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to remove container %s: %w", nameOrID, err)
	}
	return nil
}

// Reset stops and removes a container (force-remove). It does not relaunch it.
func (m *Manager) Reset(ctx context.Context, nameOrID string) error {
	// Collect mount information to remove associated volumes/directories
	var mounts []mountInfo
	{
		// nerdctl inspect -f '{{json .Mounts}}' <container>
		cmd := exec.CommandContext(ctx, m.runtime, "inspect", "-f", "{{json .Mounts}}", nameOrID)
		out, err := cmd.Output()
		if err == nil {
			// Parse JSON array of mounts
			_ = json.Unmarshal(out, &mounts)
		}
	}

	// Try stopping first
	_ = m.Stop(ctx, nameOrID)

	// Remove the container and its anonymous volumes (-v)
	{
		cmd := exec.CommandContext(ctx, m.runtime, "rm", "-f", "-v", nameOrID)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to reset container %s: %w", nameOrID, err)
		}
	}

	// 1) Remove named volumes via runtime
	for _, mnt := range mounts {
		if strings.EqualFold(mnt.Type, "volume") && strings.TrimSpace(mnt.Name) != "" {
			// nerdctl volume rm -f <name>
			cmd := exec.CommandContext(ctx, m.runtime, "volume", "rm", "-f", mnt.Name)
			_ = cmd.Run()
		}
	}

	// 2) Remove bind mount source directories if they are within the current workspace
	// This avoids deleting arbitrary system paths (which would be bad)
	if wd, err := os.Getwd(); err == nil {
		wd = filepath.Clean(wd)
		for _, mnt := range mounts {
			if strings.EqualFold(mnt.Type, "bind") && strings.TrimSpace(mnt.Source) != "" {
				src := filepath.Clean(mnt.Source)
				// Only remove if src is inside the working directory tree
				if rel, err := filepath.Rel(wd, src); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
					// Best-effort delete
					_ = os.RemoveAll(src)
				}
			}
		}
	}

	return nil
}

// GetRuntime returns the configured container runtime
func (m *Manager) GetRuntime() string {
	return m.runtime
}

// Inspect retrieves minimal metadata (creation time) for a container
func (m *Manager) Inspect(ctx context.Context, name string) (*InspectResult, error) {
	// nerdctl inspect -f '{{.Created}}' name
	cmd := exec.CommandContext(ctx, m.runtime, "inspect", "-f", "{{.Created}}", name)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to inspect container %s: %w", name, err)
	}
	createdRaw := strings.TrimSpace(string(out))
	// Try multiple time formats
	var created time.Time
	var parseErr error
	layouts := []string{time.RFC3339Nano, time.RFC3339}
	for _, layout := range layouts {
		created, parseErr = time.Parse(layout, createdRaw)
		if parseErr == nil {
			break
		}
	}
	if parseErr != nil {
		// Fallback to now if parsing fails
		created = time.Now()
	}
	return &InspectResult{Created: created}, nil
}

// Logs returns the last N log lines for a container
func (m *Manager) Logs(ctx context.Context, name string, tail int) (string, error) {
	args := []string{"logs"}
	if tail > 0 {
		args = append(args, "--tail", fmt.Sprintf("%d", tail))
	}
	args = append(args, name)
	cmd := exec.CommandContext(ctx, m.runtime, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get logs for %s: %w", name, err)
	}
	return string(out), nil
}

// IsAvailable checks if configured runtime is available
func (m *Manager) IsAvailable() bool {
	return isCommandAvailable(m.runtime) && testRuntime(m.runtime)
}

// CreateNetwork creates a new container network
func (m *Manager) CreateNetwork(ctx context.Context, name string) error {
	cmd := exec.CommandContext(ctx, m.runtime, "network", "create", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create network %s: %w", name, err)
	}
	return nil
}

// NetworkExists checks if a network already exists
func (m *Manager) NetworkExists(ctx context.Context, name string) (bool, error) {
	cmd := exec.CommandContext(ctx, m.runtime, "network", "ls", "--format", "{{.Name}}")
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("failed to list networks: %w", err)
	}

	networks := strings.Split(string(output), "\n")
	for _, network := range networks {
		if strings.TrimSpace(network) == name {
			return true, nil
		}
	}
	return false, nil
}

// ContainerExists checks if a container with the given name exists (running or stopped)
func (m *Manager) ContainerExists(ctx context.Context, name string) (bool, error) {
	cmd := exec.CommandContext(ctx, m.runtime, "ps", "-a", "--format", "{{.Names}}")
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("failed to list containers: %w", err)
	}

	containers := strings.Split(string(output), "\n")
	for _, container := range containers {
		if strings.TrimSpace(container) == name {
			return true, nil
		}
	}
	return false, nil
}
