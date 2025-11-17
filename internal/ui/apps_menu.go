// Package ui/apps_menu provides the AppsMenuModel for launching and managing applications
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zephyrdassouli/glimmy/internal/config"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zephyrdassouli/glimmy/internal/container"
	"github.com/zephyrdassouli/glimmy/internal/services"
)

// AppsMenuModel represents the app menu screen
type AppsMenuModel struct {
	containerManager    *container.Manager
	serviceManager      *services.Manager
	deployer            *services.Deployer
	templates           []*services.Template
	selectedTemplate    int
	styles              *Styles
	appsMenuStyles      *AppsMenuStyles
	message             string
	loading             bool
	loadingStep         string
	bouncyProgress      *BouncyProgressBar
	runningContainers   map[string]bool     // Track which apps are running
	stoppingContainers  map[string]bool     // Track which apps are being stopped
	resettingContainers map[string]bool     // Track which apps are being reset
	showStopConfirm     bool                // Show stop confirmation dialog
	stopAppName         string              // Name of app to stop
	showResetConfirm    bool                // Show reset confirmation dialog
	resetAppName        string              // Name of app to reset
	runningAnimation    *AnimationComponent // Pulse animation for running app indicators
	spinnerAnimation    *AnimationComponent
	windowWidth         int
	windowHeight        int
	containerLaunchArt  string
}

// NewAppsMenuModel creates a new app menu screen
func NewAppsMenuModel() *AppsMenuModel {
	containerMgr := container.NewManager()

	// Determine templates dir from config with fallback
	templatesDir := "./templates" // default
	if cfg, err := config.Load(); err == nil {
		if strings.TrimSpace(cfg.Services.TemplatesDir) != "" {
			templatesDir = cfg.Services.TemplatesDir
		}
	}
	serviceMgr := services.NewManager(templatesDir)

	// Load templates
	serviceMgr.LoadTemplates()
	allTemplates := serviceMgr.ListTemplates()

	// Filter out dependency templates (like databases, caches, etc.)
	var templates []*services.Template
	for _, template := range allTemplates {
		// Skip templates that are typically dependencies
		if !strings.HasSuffix(template.Name, "-db") &&
			!strings.Contains(template.Name, "-redis") &&
			!strings.Contains(template.Name, "-cache") &&
			!strings.Contains(template.Name, "-queue") {
			templates = append(templates, template)
		}
	}

	// Create deployer
	deployer := services.NewDeployer(containerMgr, serviceMgr)

	// Initialize bouncy・ﾟ✧ progress bar
	bouncyProg := NewBouncyProgressBar(40)

	model := &AppsMenuModel{
		containerManager:    containerMgr,
		serviceManager:      serviceMgr,
		deployer:            deployer,
		templates:           templates,
		selectedTemplate:    0,
		styles:              NewStyles(),
		appsMenuStyles:      NewAppsMenuStyles(),
		bouncyProgress:      bouncyProg,
		runningContainers:   make(map[string]bool),
		stoppingContainers:  make(map[string]bool),
		resettingContainers: make(map[string]bool),
		showStopConfirm:     false,
		stopAppName:         "",
		showResetConfirm:    false,
		resetAppName:        "",
		runningAnimation:    NewAnimation(ArrowFrames(), 10),
		spinnerAnimation:    NewAnimation(SpinnerFrames(), 15),
		containerLaunchArt:  GetContainerLaunchArt(),
	}

	// Load running containers immediately (synchronously) to avoid delay
	model.loadRunningContainersSync()

	return model
}

// NewAppsMenuModelWithInit creates a new apps menu model and initializes it
func NewAppsMenuModelWithInit() (tea.Model, tea.Cmd) {
	m := NewAppsMenuModel()
	return m, m.Init()
}

// Init implements tea.Model
func (m *AppsMenuModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinnerAnimation.Start(),
		m.runningAnimation.Start(),
		m.loadRunningContainers(),
		tea.WindowSize(),
	)
}

// Update implements tea.Model
func (m *AppsMenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	animCmd := m.runningAnimation.Update(msg)
	spinnerCmd := m.spinnerAnimation.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
	case tea.KeyMsg:
		// Don't allow navigation while loading
		if m.loading {
			switch msg.String() {
			case "esc", "q":
				return NewMainMenuWithInit(NewMainMenuConfig(0))
			}
			return m, nil
		}

		// Handle stop confirmation dialog
		if m.showStopConfirm {
			switch msg.String() {
			case "y", "Y":
				m.showStopConfirm = false
				// Set stopping state immediately
				m.stoppingContainers[m.stopAppName] = true
				// Ensure spinners keep ticking while stopping
				return m, tea.Batch(
					m.stopApp(m.stopAppName),
					tea.WindowSize(),
				)
			case "n", "N", "esc":
				m.showStopConfirm = false
				m.stopAppName = ""
				return m, nil
			}
			return m, nil
		}

		// Handle reset confirmation dialog
		if m.showResetConfirm {
			switch msg.String() {
			case "y", "Y":
				m.showResetConfirm = false
				// Set resetting state immediately
				m.resettingContainers[m.resetAppName] = true
				return m, tea.Batch(
					m.resetApp(m.resetAppName),
					tea.WindowSize(),
				)
			case "n", "N", "esc":
				m.showResetConfirm = false
				m.resetAppName = ""
				return m, nil
			}
			return m, nil
		}

		switch msg.String() {
		case "esc", "q":
			return NewMainMenuWithInit(NewMainMenuConfig(0))
		case "up", "k":
			if m.selectedTemplate > 0 {
				m.selectedTemplate--
			}
		case "down", "j":
			if m.selectedTemplate < len(m.templates)-1 {
				m.selectedTemplate++
			}
		case "enter":
			selectedApp := m.templates[m.selectedTemplate].Name
			// Don't allow interaction if app is stopping
			if m.stoppingContainers[selectedApp] || m.resettingContainers[selectedApp] {
				return m, nil
			}
			// Check if app is running
			if m.runningContainers[selectedApp] {

				return NewAppInfoModelWithInit(selectedApp)
			}
			m.containerLaunchArt = GetContainerLaunchArt()
			return m, m.launchSelectedTemplate()
		case "s":
			// Quick stop shortcut (if app is running)
			selectedApp := m.templates[m.selectedTemplate].Name
			// Don't allow interaction if app is stopping
			if m.stoppingContainers[selectedApp] {
				return m, nil
			}
			if m.runningContainers[selectedApp] {
				m.showStopConfirm = true
				m.stopAppName = selectedApp
			}
			return m, nil
		case "r":
			// Reset the app
			selectedApp := m.templates[m.selectedTemplate].Name
			if m.stoppingContainers[selectedApp] || m.resettingContainers[selectedApp] {
				return m, nil
			}
			m.showResetConfirm = true
			m.resetAppName = selectedApp
			return m, nil
		}

	case progressMsg:
		m.loadingStep = msg.step
		// Update bouncy・ﾟ✧ progress bar with the new percentage
		cmd := m.bouncyProgress.SetPercent(msg.progress)
		return m, cmd

	case progress.FrameMsg:
		// Handle progress bar frame updates
		var cmd tea.Cmd
		m.bouncyProgress, cmd = m.bouncyProgress.Update(msg)
		return m, cmd

	case launchCompleteMsg:
		m.loading = false
		m.loadingStep = ""
		if msg.success {
			m.message = msg.message
			// Reload running containers after successful launch
			return m, m.loadRunningContainers()
		} else {
			m.message = msg.message
		}
		return m, nil

	case deploymentCompleteMsg:
		// Show 100% completion briefly before exiting
		m.loadingStep = "Deployment completed successfully!"
		cmd := m.bouncyProgress.SetPercent(1.0)

		// Create a command that will set the final message after showing 100%
		finalCmd := func() tea.Msg {
			// Wait 1 second to show the 100% completion
			time.Sleep(1 * time.Second)
			return launchCompleteMsg(msg)
		}

		return m, tea.Batch(cmd, tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
			return finalCmd()
		}))

	case runningContainersLoadedMsg:
		m.runningContainers = msg.runningApps
		// Simple automatic refresh every 2 seconds
		return m, tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
			return refreshContainersMsg{}
		})

	case appStopCompleteMsg:
		// Remove from stopping containers and update running containers
		delete(m.stoppingContainers, msg.appName)
		m.runningContainers = msg.runningApps
		// Continue spinner ticking
		return m, nil

	case appResetCompleteMsg:
		// Remove from resetting containers and update running containers
		delete(m.resettingContainers, msg.appName)
		m.runningContainers = msg.runningApps
		return m, nil

	case refreshContainersMsg:
		// Periodically refresh running containers
		return m, m.loadRunningContainers()
	}

	if animCmd != nil {
		return m, animCmd
	}
	if spinnerCmd != nil {
		return m, spinnerCmd
	}
	return m, nil
}

// View implements tea.Model
func (m *AppsMenuModel) View() string {
	var s strings.Builder

	s.WriteString(m.styles.Title.Render("  Launch an App"))
	s.WriteString("\n\n")

	if len(m.templates) == 0 {
		s.WriteString(m.styles.Warning.Render("No app templates found."))
		s.WriteString("\n\n")
		s.WriteString(m.styles.Footer.Render("Press 'q' or Esc to go back"))
		return s.String()
	}

	// Show loading screen during app launch
	if m.loading {
		return m.renderLoadingView()
	}

	// Show stop confirmation dialog if needed
	if m.showStopConfirm {
		return m.renderStopConfirmationView()
	}

	// Show reset confirmation dialog
	if m.showResetConfirm {
		return m.renderResetConfirmationView()
	}

	return m.renderMainView()
}

// renderLoadingView renders the loading screen during app launch
func (m *AppsMenuModel) renderLoadingView() string {
	var s strings.Builder

	// Fun ASCII art header
	s.WriteString("\n")
	s.WriteString(m.styles.Info.Italic(false).Render(m.containerLaunchArt))

	s.WriteString(m.styles.Title.Render("󱝁 Launching App"))
	s.WriteString("\n\n")

	if m.selectedTemplate < len(m.templates) {
		template := m.templates[m.selectedTemplate]
		s.WriteString(fmt.Sprintf("  Deploying: %s %s\n", template.Icon, template.Name))
		s.WriteString(fmt.Sprintf("  Image: %s:%s\n\n", template.Container.Image, template.Container.Tag))
	}

	// Show spinner and current step
	s.WriteString(fmt.Sprintf("%s %s", m.spinnerAnimation.View(), m.loadingStep))
	s.WriteString("\n\n")

	// Show progress bar with bouncy・ﾟ✧ physics animation
	s.WriteString("Progress: ")
	s.WriteString(m.styles.Success.Render(m.bouncyProgress.View()))
	s.WriteString("\n\n")

	footer := NewFooter("󱝁 Creating homelab magic...", []string{"Press 'q' or Esc to cancel"})
	return footer.RenderAtBottom(s.String(), m.windowWidth, m.windowHeight)
}

// renderStopConfirmationView renders the stop confirmation dialog
func (m *AppsMenuModel) renderStopConfirmationView() string {
	var s strings.Builder

	s.WriteString(m.styles.Warning.Render("  Stop Confirmation"))
	s.WriteString("\n\n")
	s.WriteString(fmt.Sprintf("Are you sure you want to stop '%s'?\n", m.stopAppName))
	s.WriteString("This will stop the app and any dependencies.\n\n")
	footer := NewFooter("STOP ?!", []string{"Press 'y' to confirm", "Press 'n' or Esc to cancel"})
	return footer.RenderAtBottom(s.String(), m.windowWidth, m.windowHeight)
}

// renderResetConfirmationView renders the reset confirmation dialog
func (m *AppsMenuModel) renderResetConfirmationView() string {
	var s strings.Builder

	s.WriteString(m.styles.Warning.Render("  Reset Confirmation"))
	s.WriteString("\n\n")
	s.WriteString(fmt.Sprintf("Are you sure you want to reset '%s'?\n", m.resetAppName))
	s.WriteString("This will stop and remove the container. You can relaunch it later from this menu.\n\n")
	footer := NewFooter("RESET ?!", []string{"Press 'y' to confirm", "Press 'n' or Esc to cancel"})
	return footer.RenderAtBottom(s.String(), m.windowWidth, m.windowHeight)
}

// renderMainView renders the main app selection view
func (m *AppsMenuModel) renderMainView() string {
	var s strings.Builder

	mainBarWidth := m.windowWidth - 2

	mainInfo := m.appsMenuStyles.InfoBar.Width(mainBarWidth + 1).Render("      App")

	s.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, mainInfo))
	s.WriteString("\n")

	for i, template := range m.templates {
		// Check app status - running, stopping, or stopped
		isRunning := m.runningContainers[template.Name]
		isStopping := m.stoppingContainers[template.Name]
		isResetting := m.resettingContainers[template.Name]
		var statusIndicator string
		var appAction string

		if isStopping {
			// Show regular spinner for stopping apps
			statusIndicator = m.spinnerAnimation.View()
			appAction = " (stopping...)"
		} else if isResetting {
			statusIndicator = m.spinnerAnimation.View()
			appAction = " (resetting...)"
		} else if isRunning {
			// Show animated running indicator using the animation component
			statusIndicator = m.runningAnimation.View()
			appAction = " (running)"
		} else {
			statusIndicator = "○"
			appAction = ""
		}

		// Apply selection/running styling
		var mainBarStyle lipgloss.Style
		var statusStyle lipgloss.Style

		if m.selectedTemplate == i {
			mainBarStyle = m.appsMenuStyles.SelectedMainBar.Width(mainBarWidth)
			statusStyle = m.appsMenuStyles.SelectedStatus
		} else if isRunning {
			mainBarStyle = m.appsMenuStyles.MainBar.Width(mainBarWidth)
			statusStyle = m.appsMenuStyles.Status
		} else {
			mainBarStyle = m.appsMenuStyles.MainBar.Width(mainBarWidth)
			statusStyle = m.appsMenuStyles.Status
		}

		iconStyle := lipgloss.NewStyle().Width(3).Align(lipgloss.Center)
		titleStyle := m.appsMenuStyles.Title
		descStyle := m.appsMenuStyles.Description

		iconStr := iconStyle.Render(template.Icon)
		titleStr := titleStyle.Render(template.Name)
		descStr := descStyle.Render(template.Description + appAction)
		statusStr := statusStyle.Render(statusIndicator)

		rightContent := lipgloss.JoinVertical(
			lipgloss.Left,
			titleStr,
			descStr,
		)

		// Compose the main bar with left and right parts
		mainBarContent := lipgloss.JoinHorizontal(
			lipgloss.Top,
			lipgloss.NewStyle().Width(1).Render(""), // Spacer
			statusStr,
			lipgloss.NewStyle().Width(2).Render(""), // Spacer
			iconStr,
			lipgloss.NewStyle().Width(1).Render(""), // Spacer
			rightContent,
		)

		mainBar := mainBarStyle.Render(mainBarContent)

		s.WriteString(mainBar)
		s.WriteString("\n")
	}

	if m.message != "" {
		s.WriteString("\n")
		if strings.Contains(m.message, "success") || strings.Contains(m.message, "Successfully") {
			s.WriteString(m.styles.Success.Render(m.message))
		} else {
			s.WriteString(m.styles.Error.Render(m.message))
		}
	}

	footer := NewFooter("APPS MENU", []string{"↑↓/jk to move", "Enter to launch/view", "s to stop", "r to reset", "q/Esc to go back"})
	return footer.RenderAtBottom(s.String(), m.windowWidth, m.windowHeight)
}

// launchSelectedTemplate launches the selected service template with progress
func (m *AppsMenuModel) launchSelectedTemplate() tea.Cmd {
	// Set loading state immediately
	m.loading = true
	m.message = ""
	// Reset bouncy・ﾟ✧ progress bar
	m.bouncyProgress = NewBouncyProgressBar(40)

	return tea.Batch(
		m.launchWithProgressSteps(),
		tea.WindowSize(),
	)
}

// performLaunch does the actual app launch and returns completion status
func (m *AppsMenuModel) performLaunch() tea.Cmd {
	return func() tea.Msg {
		if m.selectedTemplate >= len(m.templates) {
			return deploymentCompleteMsg{
				success: false,
				message: "Invalid app template selection",
			}
		}

		template := m.templates[m.selectedTemplate]
		ctx := context.Background()

		// Deploy with progress tracking
		err := m.deployer.DeployService(ctx, template.Name)

		if err != nil {
			return deploymentCompleteMsg{
				success: false,
				message: fmt.Sprintf("Failed to launch %s app: %v  ( ╥﹏╥)", template.Name, err),
			}
		}

		return deploymentCompleteMsg{
			success: true,
			message: fmt.Sprintf("Successfully launched %s app! %s", template.Name, "Your app is ready and running (ﾉ◕ヮ◕)ﾉ"),
		}
	}
}

// launchWithProgressSteps launches app with animated progress steps that mirror real deployment
func (m *AppsMenuModel) launchWithProgressSteps() tea.Cmd {
	if m.selectedTemplate >= len(m.templates) {
		return func() tea.Msg {
			return launchCompleteMsg{
				success: false,
				message: "Invalid app template selection",
			}
		}
	}

	template := m.templates[m.selectedTemplate]

	// Calculate deployment steps based on template
	steps := []struct {
		message  string
		progress float64
		delay    time.Duration
	}{
		{"Setting up network infrastructure...", 0.15, 800 * time.Millisecond},
		{"Pulling container images...", 0.35, 1200 * time.Millisecond},
	}

	// Add dependency deployment steps
	for _, dep := range template.DependsOn {
		steps = append(steps, struct {
			message  string
			progress float64
			delay    time.Duration
		}{
			fmt.Sprintf("Deploying dependency: %s...", dep),
			0.35 + (0.3/float64(len(template.DependsOn)+1))*float64(len(steps)-1),
			900 * time.Millisecond,
		})
	}

	// Add final steps with better progress distribution
	steps = append(steps,
		struct {
			message  string
			progress float64
			delay    time.Duration
		}{fmt.Sprintf("Launching main service: %s...", template.Name), 0.65, 1000 * time.Millisecond},
		struct {
			message  string
			progress float64
			delay    time.Duration
		}{"Waiting for services to initialize...", 0.80, 1200 * time.Millisecond},
		struct {
			message  string
			progress float64
			delay    time.Duration
		}{"Configuring and starting containers...", 0.85, 800 * time.Millisecond}, // Changed from 95% to 85%
	)

	// Create sequence of progress messages
	var commands []tea.Cmd

	// First step immediately
	commands = append(commands, func() tea.Msg {
		return progressMsg{step: steps[0].message, progress: steps[0].progress}
	})

	// Subsequent steps with delays
	for i := 1; i < len(steps); i++ {
		step := steps[i] // Capture loop variable
		commands = append(commands, tea.Tick(step.delay, func(t time.Time) tea.Msg {
			return progressMsg{step: step.message, progress: step.progress}
		}))
	}

	// Final deployment step - perform the actual deployment (stays at 85% until done)
	commands = append(commands, tea.Tick(steps[len(steps)-1].delay, func(t time.Time) tea.Msg {
		return tea.Msg(m.performLaunch()())
	}))

	return tea.Sequence(commands...)
}

// loadRunningContainers loads the current running containers
func (m *AppsMenuModel) loadRunningContainers() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		containers, err := m.containerManager.List(ctx, false) // Only running containers

		runningApps := make(map[string]bool)

		// Even if there's an error, try to return what we can
		if err == nil {
			for _, container := range containers {
				// Check if this is a glimmy-managed container and it's actually running
				if strings.HasPrefix(container.Name, "glimmy-") &&
					(strings.Contains(strings.ToLower(container.Status), "up") ||
						strings.Contains(strings.ToLower(container.Status), "running")) {
					appName := strings.TrimPrefix(container.Name, "glimmy-")
					// Skip dependency containers when showing main app status
					if !strings.HasSuffix(appName, "-db") && !strings.Contains(appName, "-redis") {
						runningApps[appName] = true
					}
				}
			}
		}

		return runningContainersLoadedMsg{runningApps: runningApps}
	}
}

// loadRunningContainersSync loads running containers synchronously (for initialization)
func (m *AppsMenuModel) loadRunningContainersSync() {
	ctx := context.Background()
	containers, err := m.containerManager.List(ctx, false) // Only running containers

	runningApps := make(map[string]bool)

	// Even if there's an error, try to return what we can
	if err == nil {
		for _, container := range containers {
			// Check if this is a glimmy-managed container and it's actually running
			if strings.HasPrefix(container.Name, "glimmy-") &&
				(strings.Contains(strings.ToLower(container.Status), "up") ||
					strings.Contains(strings.ToLower(container.Status), "running")) {
				appName := strings.TrimPrefix(container.Name, "glimmy-")
				// Skip dependency containers when showing main app status
				if !strings.HasSuffix(appName, "-db") && !strings.Contains(appName, "-redis") {
					runningApps[appName] = true
				}
			}
		}
	}

	m.runningContainers = runningApps
}

// stopApp stops a running app with confirmation
func (m *AppsMenuModel) stopApp(appName string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		containerName := fmt.Sprintf("glimmy-%s", appName)

		if err := m.containerManager.Stop(ctx, containerName); err != nil {
			return appStopCompleteMsg{
				appName:     appName,
				success:     false,
				runningApps: m.runningContainers,
			}
		}

		// Also stop any dependencies (like databases)
		template, err := m.serviceManager.GetTemplate(appName)
		if err == nil {
			for _, dep := range template.DependsOn {
				depContainerName := fmt.Sprintf("glimmy-%s", dep)
				m.containerManager.Stop(ctx, depContainerName) // Ignore errors for dependencies
			}
		}

		// Reload running containers after stopping
		containers, err := m.containerManager.List(ctx, false)
		if err != nil {
			return appStopCompleteMsg{
				appName:     appName,
				success:     false,
				runningApps: make(map[string]bool),
			}
		}

		runningApps := make(map[string]bool)
		for _, container := range containers {
			if strings.HasPrefix(container.Name, "glimmy-") &&
				(strings.Contains(strings.ToLower(container.Status), "up") ||
					strings.Contains(strings.ToLower(container.Status), "running")) {
				name := strings.TrimPrefix(container.Name, "glimmy-")
				if !strings.HasSuffix(name, "-db") && !strings.Contains(name, "-redis") {
					runningApps[name] = true
				}
			}
		}

		return appStopCompleteMsg{
			appName:     appName,
			success:     true,
			runningApps: runningApps,
		}
	}
}

// resetApp stops and removes the app's container. It will not relaunch automatically.
func (m *AppsMenuModel) resetApp(appName string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		containerName := fmt.Sprintf("glimmy-%s", appName)

		if err := m.containerManager.Reset(ctx, containerName); err != nil {
			return appResetCompleteMsg{
				appName:     appName,
				success:     false,
				runningApps: m.runningContainers,
			}
		}

		// Also reset dependencies: stop and remove
		if template, err := m.serviceManager.GetTemplate(appName); err == nil {
			for _, dep := range template.DependsOn {
				depContainerName := fmt.Sprintf("glimmy-%s", dep)
				_ = m.containerManager.Reset(ctx, depContainerName)
			}
		}

		// After reset, query running containers again
		containers, err := m.containerManager.List(ctx, false)
		if err != nil {
			return appResetCompleteMsg{
				appName:     appName,
				success:     false,
				runningApps: make(map[string]bool),
			}
		}

		runningApps := make(map[string]bool)
		for _, container := range containers {
			if strings.HasPrefix(container.Name, "glimmy-") &&
				(strings.Contains(strings.ToLower(container.Status), "up") ||
					strings.Contains(strings.ToLower(container.Status), "running")) {
				name := strings.TrimPrefix(container.Name, "glimmy-")
				if !strings.HasSuffix(name, "-db") && !strings.Contains(name, "-redis") {
					runningApps[name] = true
				}
			}
		}

		return appResetCompleteMsg{
			appName:     appName,
			success:     true,
			runningApps: runningApps,
		}
	}
}
