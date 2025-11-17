// Package ui/system_info provides the SystemInfoModel for viewing system information
package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zephyrdassouli/glimmy/internal/system"
)

// SystemInfoModel represents the system info screen
type SystemInfoModel struct {
	systemManager    *system.Manager
	systemInfo       *system.Info
	styles           *Styles
	systemInfoStyles *SystemInfoStyles
	message          string
	loading          bool
	storageWidgets   []*StorageWidget
	windowWidth      int
	windowHeight     int
	animator         *SystemInfoAnimator
	matrixWidget     MatrixWidget
}

// NewSystemInfoModel creates a new system info screen
func NewSystemInfoModel() *SystemInfoModel {
	model := &SystemInfoModel{
		systemManager:    system.NewManager(),
		styles:           NewStyles(),
		systemInfoStyles: NewSystemInfoStyles(),
		loading:          true,
		storageWidgets:   []*StorageWidget{},
		animator:         NewSystemInfoAnimator(),
		matrixWidget:     NewMatrixWidget(40, 20), // Default size
	}
	return model
}

func NewSystemInfoModelWithInit() (*SystemInfoModel, tea.Cmd) {
	m := NewSystemInfoModel()
	return m, m.Init()
}

// Init implements tea.Model
func (m *SystemInfoModel) Init() tea.Cmd {
	return tea.Batch(
		m.loadSystemInfo(),
		m.animator.Start(),
		m.matrixWidget.Init(),
		tea.WindowSize(),
	)
}

// Update implements tea.Model
func (m *SystemInfoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	// Update animator
	if animCmd := m.animator.Update(msg); animCmd != nil {
		cmds = append(cmds, animCmd)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		// Update Matrix widget size based on available space (bounded)
		rightPanelWidth := msg.Width/2 - 2 // Half screen minus spacing between columns
		// Reserve some vertical space for top bars and footer, clamp height
		availableHeight := msg.Height - 9
		if availableHeight < 10 {
			availableHeight = 10
		}
		if availableHeight > 40 {
			availableHeight = 40
		}
		if rightPanelWidth > 10 {
			// Account for container border only (no padding)
			innerW := rightPanelWidth - 2
			if innerW < 1 {
				innerW = 1
			}
			innerH := availableHeight - 2
			if innerH < 1 {
				innerH = 1
			}
			m.matrixWidget = NewMatrixWidget(innerW, innerH)
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			return NewMainMenuWithInit(NewMainMenuConfig(1))
		case "r":
			cmds = append(cmds, m.loadSystemInfo())
		}

	case systemInfoLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.message = fmt.Sprintf("Having trouble gathering system info: %v", msg.err)
			m.systemInfo = nil
		} else {
			m.systemInfo = msg.systemInfo
			m.message = ""

			// Initialize animator with proper styles if not already done
			if m.animator.fields[0] == nil {
				m.animator.InitializeFields(
					m.systemInfoStyles.Hostname,
					m.systemInfoStyles.Kernel,
					m.systemInfoStyles.Uptime,
				)
				// Start animations after initialization
				cmds = append(cmds, m.animator.Start())
			}

			// Update animator with new values
			m.animator.UpdateValues(
				m.systemInfo.Hostname,
				m.systemInfo.Kernel,
				system.FormatDuration(m.systemInfo.Uptime),
			)

			// Create and update storage widgets for each disk only when new info arrives
			// Filter out duplicate or pseudo disks, but keep all block devices
			disks := []system.DiskInfo{}
			seen := make(map[string]bool)
			for _, disk := range m.systemInfo.Disk {
				// Only show block devices with a mountpoint and nonzero size
				if disk.Total == 0 || disk.Mountpoint == "" {
					continue
				}
				key := disk.Device + disk.Mountpoint
				if seen[key] {
					continue
				}
				seen[key] = true
				disks = append(disks, disk)
			}
			// Sort by mountpoint for stable display
			sort.Slice(disks, func(i, j int) bool {
				return disks[i].Mountpoint < disks[j].Mountpoint
			})

			m.storageWidgets = make([]*StorageWidget, len(disks))

			for i, disk := range disks {
				usedGB := float64(disk.Used) / (1024 * 1024 * 1024)
				totalGB := float64(disk.Total) / (1024 * 1024 * 1024)
				label := m.systemInfoStyles.Disk.Render(fmt.Sprintf("Disk (%s)", disk.Mountpoint))
				widget := NewStorageWidget(label, usedGB, totalGB, 30)

				// Set the usage and collect the command
				cmd := widget.SetUsage(usedGB, totalGB)
				if cmd != nil {
					cmds = append(cmds, cmd)
				}

				m.storageWidgets[i] = widget
			}
		}

	case progress.FrameMsg:
		// Forward progress frame messages to all storage widgets
		for i, widget := range m.storageWidgets {
			if widget != nil {
				updatedWidget, cmd := widget.Update(msg)
				m.storageWidgets[i] = updatedWidget
				if cmd != nil {
					cmds = append(cmds, cmd)
				}
			}
		}
	case matrixFrameMsg:
		// Update Matrix widget
		var cmd tea.Cmd
		m.matrixWidget, cmd = m.matrixWidget.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	if len(cmds) > 0 {
		return m, tea.Batch(cmds...)
	}
	return m, nil
}

func (m *SystemInfoModel) View() string {
	if m.loading {
		var s strings.Builder
		s.WriteString(m.styles.Info.Render("Gathering system intel like a pro hacker..."))
		s.WriteString("\n\n")
		s.WriteString(m.styles.Footer.Render("Press 'q' or Esc to go back"))
		return s.String()
	}

	if m.systemInfo == nil {
		footer := NewFooter("SYSTEM INFO", []string{"Press 'r' to refresh", "q/Esc to go back"})
		return footer.RenderAtBottom(m.styles.Error.Render(m.message), m.windowWidth, m.windowHeight)
	}

	var content strings.Builder

	// Top: 3 animated fields (Hostname, Kernel, Uptime)
	content.WriteString(m.animator.View())
	content.WriteString("\n\n")

	// Calculate layout dimensions
	leftPanelWidth := (m.windowWidth / 2) - 2
	rightPanelWidth := (m.windowWidth / 2) - 2

	if leftPanelWidth < 30 {
		leftPanelWidth = 30
	}
	if rightPanelWidth < 30 {
		rightPanelWidth = 30
	}

	// Left side: Storage and system info containers
	var leftPanel strings.Builder

	// Storage Stats
	storage := m.systemInfoStyles.Storage.Render("Storage Stats") + "\n"
	if len(m.storageWidgets) > 0 {
		widgetWidth := 0
		for _, widget := range m.storageWidgets {
			if widget != nil {
				w := lipgloss.Width(widget.View())
				if w > widgetWidth {
					widgetWidth = w
				}
			}
		}
		if widgetWidth == 0 {
			widgetWidth = 38 // fallback default
		}
		maxPerRow := leftPanelWidth / widgetWidth
		if maxPerRow < 1 {
			maxPerRow = 1
		}
		spacerStyle := lipgloss.NewStyle().Width(2)
		spacer := spacerStyle.Render("")
		var rows []string
		var currentRow []string
		for i, widget := range m.storageWidgets {
			if widget == nil {
				continue
			}
			if len(currentRow) > 0 {
				currentRow = append(currentRow, spacer)
			}
			currentRow = append(currentRow, widget.View())
			if (i+1)%maxPerRow == 0 {
				rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, currentRow...))
				currentRow = []string{}
			}
		}
		if len(currentRow) > 0 {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, currentRow...))
		}
		storage += lipgloss.JoinVertical(lipgloss.Left, rows...)
	}

	storageContainer := m.systemInfoStyles.StorageContainer.Width(leftPanelWidth)
	leftPanel.WriteString(storageContainer.Render(storage))
	leftPanel.WriteString("\n")

	// Memory Status
	mem := m.systemInfoStyles.Memory.Render("Memory Status") + "\n" +
		fmt.Sprintf("%s %s\n",
			m.styles.Muted.Render("Total ·"),
			system.FormatBytes(m.systemInfo.Memory.Total),
		) +
		fmt.Sprintf("%s %s (%.1f%%)\n",
			m.styles.Muted.Render("Used ·"),
			system.FormatBytes(m.systemInfo.Memory.Used),
			m.systemInfo.Memory.UsedPercent,
		) +
		fmt.Sprintf("%s %s",
			m.styles.Muted.Render("Available ·"),
			system.FormatBytes(m.systemInfo.Memory.Available),
		)

	memoryContainer := m.systemInfoStyles.MemoryContainer.Width(leftPanelWidth)
	leftPanel.WriteString(memoryContainer.Render(mem))
	leftPanel.WriteString("\n")

	// Power Consumption
	power := m.systemInfoStyles.Power.Render("Power Consumption") + "\n" +
		fmt.Sprintf("%s %s",
			m.styles.Muted.Render("Usage ·"),
			system.FormatPower(m.systemInfo.Power),
		)

	powerContainer := m.systemInfoStyles.PowerContainer.Width(leftPanelWidth)
	leftPanel.WriteString(powerContainer.Render(power))

	// Load Average (if available)
	if len(m.systemInfo.LoadAverages) >= 3 {
		loadStr := m.systemInfoStyles.Load.Render("Load Average") + "\n"
		loadStr += fmt.Sprintf("%s %.2f\n", m.styles.Muted.Render("1m ·"), m.systemInfo.LoadAverages[0])
		loadStr += fmt.Sprintf("%s %.2f\n", m.styles.Muted.Render("5m ·"), m.systemInfo.LoadAverages[1])
		loadStr += fmt.Sprintf("%s %.2f", m.styles.Muted.Render("15m ·"), m.systemInfo.LoadAverages[2])

		loadContainer := m.systemInfoStyles.LoadContainer.Width(leftPanelWidth)
		leftPanel.WriteString("\n")
		leftPanel.WriteString(loadContainer.Render(loadStr))
	}

	// Network (if available)
	if len(m.systemInfo.Network) > 0 {
		// Get the primary/active network interface
		activeInterface, err := m.systemManager.GetPrimaryNetworkInterface()

		// Display network info if we found an active interface
		if err == nil && activeInterface != nil {
			networkStr := m.systemInfoStyles.Network.Render("Network") + "\n"

			// Display interface name
			networkStr += fmt.Sprintf("%s %s\n", m.styles.Muted.Render("Interface ·"), activeInterface.Name)

			// Display IP address (prefer non-link-local IPv4)
			ipAddr := "N/A"
			for _, addr := range activeInterface.Addresses {
				if !strings.HasPrefix(addr, "169.254.") && !strings.HasPrefix(addr, "fe80:") && !strings.Contains(addr, ":") {
					ipAddr = addr
					break
				}
			}
			networkStr += fmt.Sprintf("%s %s\n", m.styles.Muted.Render("IP Address ·"), ipAddr)

			// Display MAC address
			macAddr := "N/A"
			if activeInterface.MACAddress != "" {
				macAddr = activeInterface.MACAddress
			}
			networkStr += fmt.Sprintf("%s %s", m.styles.Muted.Render("MAC Address ·"), macAddr)

			networkContainer := m.systemInfoStyles.NetworkContainer.Width(leftPanelWidth)
			leftPanel.WriteString("\n")
			leftPanel.WriteString(networkContainer.Render(networkStr))
		}
	}

	// Right side: Matrix widget with fixed height constraint
	matrixContent := m.matrixWidget.View()

	// Create a fixed-size container for the Matrix widget (no padding)
	matrixContainer := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Colors.Primary).
		Render(matrixContent)

	// Combine left and right panels horizontally
	mainContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		leftPanel.String(),
		strings.Repeat(" ", 2), // Spacer between panels
		matrixContainer,
	)

	content.WriteString(mainContent)

	if m.message != "" {
		content.WriteString("\n")
		content.WriteString(m.styles.Error.Render(m.message))
	}

	footer := NewFooter("SYSTEM INFO", []string{"Press 'r' to refresh", "q/Esc to go back"})
	return footer.RenderAtBottom(content.String(), m.windowWidth, m.windowHeight)
}

// loadSystemInfo loads system information
func (m *SystemInfoModel) loadSystemInfo() tea.Cmd {
	return func() tea.Msg {
		info, err := m.systemManager.GetInfo()
		return systemInfoLoadedMsg{
			systemInfo: info,
			err:        err,
		}
	}
}
