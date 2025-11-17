// Package ui/app_info provides the AppInfoModel for viewing application details
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zephyrdassouli/glimmy/internal/container"
)

// AppInfoModel represents the view for a single application's details
type AppInfoModel struct {
	appName         string
	containerName   string
	styles          *Styles
	message         string
	windowWidth     int
	windowHeight    int
	containerMgr    *container.Manager
	containerMeta   *container.Container
	inspectData     *container.InspectResult
	logs            []string
	logsTail        int
	lastLogsFetch   time.Time
	loading         bool
	lastInspectErr  error
	terminal        *ContainerTerminalModel
	uptimeAnimation *AnimationComponent
	pendingTermInit tea.Cmd // holds terminal init cmd so it's not lost when created asynchronously
}

// NewAppInfoModel creates a new AppInfoModel for the given app name
func NewAppInfoModel(appName string) *AppInfoModel {
	containerName := fmt.Sprintf("glimmy-%s", strings.ToLower(strings.ReplaceAll(appName, " ", "-")))
	return &AppInfoModel{
		appName:         appName,
		containerName:   containerName,
		styles:          NewStyles(),
		containerMgr:    container.NewManager(),
		logsTail:        50,
		loading:         true,
		uptimeAnimation: NewAnimation(SpinnerFrames(), 10),
	}
}

// NewAppInfoModelWithInit creates a new AppInfoModel and returns it with its Init command
func NewAppInfoModelWithInit(appName string) (tea.Model, tea.Cmd) {
	m := NewAppInfoModel(appName)
	return m, m.Init()
}

// Init implements tea.Model
func (m *AppInfoModel) Init() tea.Cmd {
	return tea.Batch(
		tea.WindowSize(),
		m.loadContainerInfo(),
		m.fetchLogs(),
		m.uptimeAnimation.Start(),
		m.startLogRefresh(),
	)
}

// Update implements tea.Model
func (m *AppInfoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	// If we have a deferred terminal init command (to start its animation), queue it but still process current msg
	if m.pendingTermInit != nil {
		cmds = append(cmds, m.pendingTermInit)
		m.pendingTermInit = nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height

	case logRefreshMsg:
		// Refresh logs automatically
		cmds = append(cmds, m.fetchLogs(), m.startLogRefresh())

	case logsFetchedMsg:
		// Update logs when fetch completes
		if msg.err == nil {
			m.logs = msg.logs
			m.lastLogsFetch = time.Now()
		}

	}
	// React to terminal exit signal
	if _, ok := msg.(terminalExitMsg); ok {
		return NewAppsMenuModelWithInit()
	}

	// Pass message to embedded terminal if present (after handling global keys)
	if m.terminal != nil {
		updated, tcmd := m.terminal.Update(msg)
		if tm, ok := updated.(*ContainerTerminalModel); ok {
			m.terminal = tm
		}
		if tcmd != nil {
			cmds = append(cmds, tcmd)
		}
	}

	if animCmd := m.uptimeAnimation.Update(msg); animCmd != nil {
		cmds = append(cmds, animCmd)
	}

	if len(cmds) > 0 {
		return m, tea.Batch(cmds...)
	}
	return m, nil
}

// View implements tea.Model
func (m *AppInfoModel) View() string {
	if m.windowWidth == 0 {
		m.windowWidth = 120
	}
	if m.windowHeight == 0 {
		m.windowHeight = 30
	}

	leftWidth := m.windowWidth / 2
	if leftWidth < 30 {
		leftWidth = 30
	}
	rightWidth := m.windowWidth - leftWidth - 4

	// Available content height (leave some room for footer)
	availableHeight := m.windowHeight - 2
	if availableHeight < 10 {
		availableHeight = 10
	}
	// Panel interior target height (subtract border lines = 2)
	panelContentHeight := availableHeight - 2
	if panelContentHeight < 5 {
		panelContentHeight = 5
	}

	// Build left panel
	var left strings.Builder
	left.WriteString(m.styles.Title.Render(m.appName))
	left.WriteString("\n")

	// Always show uptime to maintain consistent layout
	var uptimeStr string
	if m.loading {
		uptimeStr = "loading..."
	} else if m.containerMeta == nil {
		uptimeStr = "unavailable"
	} else if m.inspectData != nil {
		uptime := time.Since(m.inspectData.Created).Round(time.Second)
		uptimeStr = uptime.String()
	} else {
		uptimeStr = "unknown"
	}
	left.WriteString(fmt.Sprintf("%s %s %s\n",
		m.styles.Secondary.Italic(true).Render(m.uptimeAnimation.View()),
		m.styles.Secondary.Italic(true).Render("Uptime:"),
		m.styles.Muted.Render(uptimeStr),
	))

	// Always show ports to maintain consistent layout
	var portsStr string
	if m.loading {
		portsStr = "loading..."
	} else if m.containerMeta == nil {
		portsStr = "unavailable"
	} else if len(m.containerMeta.Ports) > 0 {
		var portNumbers []string
		for _, port := range m.containerMeta.Ports {
			parts := strings.Split(port, ":")
			if len(parts) > 1 {
				portNumbers = append(portNumbers, parts[len(parts)-1])
			} else {
				portNumbers = append(portNumbers, port)
			}
		}
		portsStr = strings.Join(portNumbers, ", ")
	} else {
		portsStr = "none"
	}
	left.WriteString(fmt.Sprintf("%s %s\n",
		m.styles.Info.Render("Ports:"),
		m.styles.Muted.Render(portsStr),
	))

	// Always show health to maintain consistent layout
	var health string
	if m.loading {
		health = "loading..."
	} else if m.containerMeta == nil {
		health = "unavailable"
	} else {
		health = "Unknown"
		statusLower := strings.ToLower(m.containerMeta.Status)
		if strings.Contains(statusLower, "up") || strings.Contains(statusLower, "running") {
			health = "Healthy"
		} else if strings.Contains(statusLower, "exited") || strings.Contains(statusLower, "dead") {
			health = "Unhealthy"
		}
	}
	left.WriteString(fmt.Sprintf("%s %s\n",
		m.styles.Success.Italic(true).PaddingLeft(2).Render("Health:"),
		m.styles.Muted.Render(health),
	))

	// Render logs with a small left padding and a titled header
	if len(m.logs) > 0 {
		// Title above logs
		left.WriteString("\n")
		left.WriteString(m.styles.Warning.Italic(true).PaddingLeft(2).Render("Logs:") + "\n")
		// Render logs block with consistent left padding for all lines, including wrapped lines
		logPad := lipgloss.NewStyle().PaddingLeft(3)
		maxLogs := min(len(m.logs), 15)
		for _, line := range m.logs[len(m.logs)-maxLogs:] {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			// Wrap log line to fit left panel width minus padding
			wrapWidth := leftWidth - 7 // account for padding and border
			wrapped := lipgloss.NewStyle().Width(wrapWidth).Render(trimmed)
			for _, subline := range strings.Split(wrapped, "\n") {
				left.WriteString(logPad.Render(m.styles.Muted.Render(subline)) + "\n")
			}
		}
	}

	// Trim left content to fit
	leftLines := strings.Split(left.String(), "\n")
	if len(leftLines) > panelContentHeight {
		// Keep last log lines but retain header portion: take first 8 lines then ellipsis then tail
		headKeep := min(8, panelContentHeight-3)
		tailSpace := panelContentHeight - headKeep - 1
		if tailSpace < 0 {
			tailSpace = 0
		}
		tail := leftLines[len(leftLines)-tailSpace:]
		newLines := append(leftLines[:headKeep], "…")
		newLines = append(newLines, tail...)
		leftLines = newLines
	}
	leftRendered := strings.Join(leftLines, "\n")
	// Left panel: no border, keep internal padding so content has breathing room
	leftPanel := lipgloss.NewStyle().
		Width(leftWidth).
		Padding(0, 1).Render(leftRendered)

	// Right panel: embedded interactive terminal - always maintain consistent height
	var rightPanelContent string
	termInnerWidth := rightWidth - 3
	if termInnerWidth < 20 {
		termInnerWidth = rightWidth
	}
	termInnerHeight := panelContentHeight
	if termInnerHeight < 5 {
		termInnerHeight = 5
	}

	if m.terminal != nil {
		// Size terminal to available region
		m.terminal.SetSize(termInnerWidth, termInnerHeight)
		rightPanelContent = m.terminal.View()
		// If terminal is wider than we want, we can clip lines
		lines := strings.Split(rightPanelContent, "\n")
		if len(lines) > panelContentHeight+4 { // leave some headroom
			lines = lines[len(lines)-(panelContentHeight+4):]
		}
		rightPanelContent = strings.Join(lines, "\n")
	} else {
		// Show placeholder with consistent styling and height
		rightPanelContent = lipgloss.NewStyle().
			Width(termInnerWidth).
			Height(termInnerHeight).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(m.styles.Info.GetForeground()).
			Padding(0, 1).
			Render("Initializing terminal...")
	}

	// Ensure consistent width and height for the right panel
	rightPanel := lipgloss.NewStyle().Width(rightWidth).Render(rightPanelContent)

	// Insert a spacer so the right panel is aligned to the right edge
	spacerWidth := m.windowWidth - leftWidth - rightWidth
	if spacerWidth < 0 {
		spacerWidth = 0
	}
	spacer := lipgloss.NewStyle().Width(spacerWidth).Render("")
	content := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, spacer, rightPanel)

	footer := NewFooter("APP DETAILS", []string{"Press Esc or type 'exit' to leave"})
	return footer.RenderAtBottom(content, m.windowWidth, m.windowHeight)
}

// loadContainerInfo fetches container list and matches the app
func (m *AppInfoModel) loadContainerInfo() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		containers, err := m.containerMgr.List(ctx, true)
		if err != nil {
			m.message = err.Error()
			m.loading = false
			return nil
		}
		var matched *container.Container
		for _, c := range containers {
			if c.Name == m.containerName {
				matched = &c
				break
			}
		}
		if matched != nil {
			m.containerMeta = matched
			inspect, err := m.containerMgr.Inspect(ctx, matched.Name)
			if err == nil {
				m.inspectData = inspect
			} else {
				m.lastInspectErr = err
			}
			// Initialize embedded terminal once container is known
			if m.terminal == nil {
				m.terminal = NewContainerTerminalEmbedded(*matched)
				// Capture its init command (animation Start) to run on next Update cycle
				m.pendingTermInit = m.terminal.Init()
			}
		}
		m.loading = false
		return nil
	}
}

// startLogRefresh starts the log refresh timer
func (m *AppInfoModel) startLogRefresh() tea.Cmd {
	return tea.Tick(time.Second*3, func(t time.Time) tea.Msg {
		return logRefreshMsg{}
	})
}

// logsFetchedMsg represents the result of fetching logs
type logsFetchedMsg struct {
	logs []string
	err  error
}

// fetchLogs retrieves container logs
func (m *AppInfoModel) fetchLogs() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		logs, err := m.containerMgr.Logs(ctx, m.containerName, m.logsTail)
		if err != nil {
			return logsFetchedMsg{logs: nil, err: err}
		}
		return logsFetchedMsg{logs: strings.Split(logs, "\n"), err: nil}
	}
}
