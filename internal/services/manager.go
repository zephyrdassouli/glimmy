// Package services provides service template management for Glimmy
//
// This package carefully handles the creation, parsing, and deployment of service templates (with lot of love <3)
package services

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Template represents a service template
type Template struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Version     string            `yaml:"version"`
	Category    string            `yaml:"category"`
	Author      string            `yaml:"author"`
	Tags        []string          `yaml:"tags"`
	Icon        string            `yaml:"icon,omitempty"`
	Container   ContainerConfig   `yaml:"container"`
	Ports       []PortMapping     `yaml:"ports"`
	Volumes     []VolumeMapping   `yaml:"volumes"`
	Environment map[string]string `yaml:"environment"`
	Networks    []string          `yaml:"networks,omitempty"`
	DependsOn   []string          `yaml:"depends_on,omitempty"`
	HealthCheck *HealthCheck      `yaml:"health_check,omitempty"`
}

// ContainerConfig holds container-specific configuration
type ContainerConfig struct {
	Image   string   `yaml:"image"`
	Tag     string   `yaml:"tag"`
	Command []string `yaml:"command,omitempty"`
	User    string   `yaml:"user,omitempty"`
}

// PortMapping defines a port mapping between host and container
type PortMapping struct {
	Host      int    `yaml:"host"`
	Container int    `yaml:"container"`
	Protocol  string `yaml:"protocol,omitempty"` // tcp, udp
}

// VolumeMapping defines a volume mount
type VolumeMapping struct {
	Host      string `yaml:"host"`
	Container string `yaml:"container"`
	ReadOnly  bool   `yaml:"readonly,omitempty"`
}

// HealthCheck defines health check configuration
type HealthCheck struct {
	Command     []string `yaml:"command"`
	Interval    string   `yaml:"interval,omitempty"`
	Timeout     string   `yaml:"timeout,omitempty"`
	Retries     int      `yaml:"retries,omitempty"`
	StartPeriod string   `yaml:"start_period,omitempty"`
}

// Manager handles service template operations
type Manager struct {
	templatesDir string
	templates    map[string]*Template
}

// NewManager creates a new service template manager
func NewManager(templatesDir string) *Manager {
	return &Manager{
		templatesDir: templatesDir,
		templates:    make(map[string]*Template),
	}
}

// LoadTemplates loads all service templates from the templates directory
func (m *Manager) LoadTemplates() error {
	if _, err := os.Stat(m.templatesDir); os.IsNotExist(err) {
		return fmt.Errorf("templates directory does not exist: %w", err)
	}

	// Walk through the templates directory and load YAML files
	err := filepath.WalkDir(m.templatesDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Only process YAML files
		if d.IsDir() || (!strings.HasSuffix(strings.ToLower(path), ".yaml") && !strings.HasSuffix(strings.ToLower(path), ".yml")) {
			return nil
		}

		template, err := m.loadTemplate(path)
		if err != nil {
			return fmt.Errorf("failed to load template %s: %w", path, err)
		}

		m.templates[template.Name] = template
		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to load templates: %w", err)
	}

	return nil
}

// loadTemplate loads a single template from a file
func (m *Manager) loadTemplate(path string) (*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file: %w", err)
	}

	var template Template
	if err := yaml.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template YAML: %w", err)
	}

	// Validate required fields
	if template.Name == "" {
		return nil, fmt.Errorf("template name is required")
	}
	if template.Container.Image == "" {
		return nil, fmt.Errorf("container image is required")
	}

	// Set default values
	if template.Container.Tag == "" {
		template.Container.Tag = "latest"
	}

	return &template, nil
}

// GetTemplate returns a template by name
func (m *Manager) GetTemplate(name string) (*Template, error) {
	template, exists := m.templates[name]
	if !exists {
		return nil, fmt.Errorf("template %s not found", name)
	}
	return template, nil
}

// ListTemplates returns all available templates sorted alphabetically by name
func (m *Manager) ListTemplates() []*Template {
	templates := make([]*Template, 0, len(m.templates))
	for _, template := range m.templates {
		templates = append(templates, template)
	}
	// Sort templates alphabetically by name for consistent ordering
	sort.Slice(templates, func(i, j int) bool {
		return templates[i].Name < templates[j].Name
	})
	return templates
}

// ListTemplatesByCategory returns templates filtered by category
func (m *Manager) ListTemplatesByCategory(category string) []*Template {
	var templates []*Template
	for _, template := range m.templates {
		if strings.EqualFold(template.Category, category) {
			templates = append(templates, template)
		}
	}
	return templates
}

// GetCategories returns all unique categories
func (m *Manager) GetCategories() []string {
	categories := make(map[string]bool)
	for _, template := range m.templates {
		if template.Category != "" {
			categories[template.Category] = true
		}
	}

	result := make([]string, 0, len(categories))
	for category := range categories {
		result = append(result, category)
	}
	return result
}

// ValidateTemplate validates a template configuration
func (m *Manager) ValidateTemplate(template *Template) error {
	if template.Name == "" {
		return fmt.Errorf("template name is required")
	}
	if template.Container.Image == "" {
		return fmt.Errorf("container image is required")
	}

	// Validate port mappings
	for _, port := range template.Ports {
		if port.Host <= 0 || port.Host > 65535 {
			return fmt.Errorf("invalid host port: %d", port.Host)
		}
		if port.Container <= 0 || port.Container > 65535 {
			return fmt.Errorf("invalid container port: %d", port.Container)
		}
	}

	return nil
}
