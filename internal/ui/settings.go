// Package ui/settings provides the SettingsModel for viewing your server settings
package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/zephyrdassouli/glimmy/internal/network"
	"github.com/zephyrdassouli/glimmy/internal/system"
)

// settingsSection represents different sections in settings
type settingsSection int

const (
	networkSection settingsSection = iota
	systemSection
	aboutSection
)

// networkDataMsg contains network data updates
type networkDataMsg struct {
	interfaces   []network.Interface
	wifiNetworks []network.WiFiNetwork
	stats        network.NetworkStats
	err          error
}

// SettingsModel represents the view for settings
type SettingsModel struct {
	styles              *Styles
	settingsStyles      *SettingsStyles
	message             string
	windowWidth         int
	windowHeight        int
	networkManager      *network.Manager
	systemManager       *system.Manager
	currentSection      settingsSection
	selectedIndex       int
	interfaces          []network.Interface
	wifiNetworks        []network.WiFiNetwork
	networkStats        network.NetworkStats
	loading             bool
	lastRefresh         time.Time
	showDetails         bool
	selectedInterface   int
	showWiFiPassword    bool
	wifiPassword        string
	connectingToWiFi    bool
	selectedWiFiIndex   int // index within wifiNetworks slice when entering password
	showUpgradeConfirm  bool
	checkingUpgrades    bool
	upgrading           bool
	upgradeCount        int
	packageUpgradeCount int
	glimmyUpdatePending bool
	upgradeSpinner      *AnimationComponent
	checkSpinner        *AnimationComponent
	scanDots            *AnimationComponent
}

// NewSettingsModel creates a new SettingsModel
func NewSettingsModel() *SettingsModel {
	return &SettingsModel{
		styles:         NewStyles(),
		settingsStyles: NewSettingsStyles(),
		networkManager: network.NewManager(),
		systemManager:  system.NewManager(),
		currentSection: networkSection,
		loading:        true,
	}
}

// NewSettingsModelWithInit creates a new SettingsModel and returns it with its Init command
func NewSettingsModelWithInit() (tea.Model, tea.Cmd) {
	m := NewSettingsModel()
	return m, m.Init()
}

// Init implements tea.Model
func (m *SettingsModel) Init() tea.Cmd {
	// Initialize wifi scanning dots animation
	m.scanDots = NewAnimation(DotsFrames(), 5)
	return tea.Batch(
		tea.WindowSize(),
		m.loadNetworkData(),
		m.startNetworkRefresh(),
		m.scanDots.Start(),
	)
}

// Update implements tea.Model
func (m *SettingsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
	case tea.KeyMsg:
		// If Upgrade confirmation popup is active, handle it first
		if m.showUpgradeConfirm {
			// While upgrading, ignore all key input
			if m.upgrading {
				return m, nil
			}
			switch msg.Type {
			case tea.KeyEsc:
				m.showUpgradeConfirm = false
				m.checkingUpgrades = false
				m.upgrading = false
				if m.upgradeSpinner != nil {
					m.upgradeSpinner.Stop()
					m.upgradeSpinner = nil
				}
				if m.checkSpinner != nil {
					m.checkSpinner.Stop()
					m.checkSpinner = nil
				}
			case tea.KeyEnter:
				if m.checkingUpgrades || m.upgrading {
					// ignore while busy
					return m, nil
				}
				if m.upgradeCount <= 0 {
					// Nothing to do
					m.message = "Your system is up to date."
					m.showUpgradeConfirm = false
				} else {
					// Start upgrade
					m.upgrading = true
					// start spinner
					m.upgradeSpinner = NewAnimation(SpinnerFrames(), 12)
					if tick := m.upgradeSpinner.Start(); tick != nil {
						cmds = append(cmds, tick)
					}
					cmds = append(cmds, m.upgradeAllPackages())
				}
			}
			return m, tea.Batch(cmds...)
		}
		// If WiFi password popup is active, capture input before other handling
		if m.showWiFiPassword {
			switch msg.Type {
			case tea.KeyRunes:
				// Append typed characters to password (basic filtering)
				for _, r := range msg.Runes {
					if r >= 32 && r < 127 { // printable ASCII
						m.wifiPassword += string(r)
					}
				}
			case tea.KeyBackspace, tea.KeyDelete:
				if len(m.wifiPassword) > 0 {
					m.wifiPassword = m.wifiPassword[:len(m.wifiPassword)-1]
				}
			case tea.KeyEsc:
				m.showWiFiPassword = false
				m.wifiPassword = ""
				m.connectingToWiFi = false
			case tea.KeyEnter:
				// Initiate connection with entered password
				if m.selectedWiFiIndex >= 0 && m.selectedWiFiIndex < len(m.wifiNetworks) {
					ssid := m.wifiNetworks[m.selectedWiFiIndex].SSID
					cmds = append(cmds, m.connectToWiFi(ssid, m.wifiPassword))
					m.connectingToWiFi = true
				}
			}
			return m, tea.Batch(cmds...)
		}
		switch msg.String() {
		case "esc", "q":
			return NewMainMenuWithInit(NewMainMenuConfig(2))
		case "tab":
			// Cycle through sections
			switch m.currentSection {
			case networkSection:
				m.currentSection = systemSection
			case systemSection:
				m.currentSection = aboutSection
			case aboutSection:
				m.currentSection = networkSection
			}
			m.selectedIndex = 0
			m.showDetails = false
		case "up", "k":
			switch m.currentSection {
			case networkSection:
				if m.showDetails {
					if m.selectedInterface > 0 {
						m.selectedInterface--
					}
				} else if m.selectedIndex > 0 {
					m.selectedIndex--
				}
			case systemSection:
				if m.selectedIndex > 0 {
					m.selectedIndex--
				}
			}
		case "down", "j":
			switch m.currentSection {
			case networkSection:
				if m.showDetails {
					if m.selectedInterface < len(m.interfaces)-1 {
						m.selectedInterface++
					}
				} else {
					ethernetCount := 0
					for _, iface := range m.interfaces {
						if iface.Type == "ethernet" {
							ethernetCount++
						}
					}
					totalItems := ethernetCount + len(m.wifiNetworks)
					if m.selectedIndex < totalItems-1 {
						m.selectedIndex++
					}
				}
			case systemSection:
				actions := m.getSystemActions()
				if len(actions) == 0 {
					break
				}
				if m.selectedIndex < len(actions)-1 {
					m.selectedIndex++
				}
			}
		case "enter", " ":
			switch m.currentSection {
			case networkSection:
				if m.showDetails {
					selectedIface := m.interfaces[m.selectedInterface]
					newState := selectedIface.State != "up"
					cmds = append(cmds, m.toggleInterface(selectedIface.Name, newState))
				} else {
					ethernetCount := 0
					for _, iface := range m.interfaces {
						if iface.Type == "ethernet" {
							ethernetCount++
						}
					}

					if m.selectedIndex < ethernetCount {
						m.showDetails = true
						m.selectedInterface = m.selectedIndex
					} else {
						wifiIndex := m.selectedIndex - ethernetCount
						if wifiIndex < len(m.wifiNetworks) {
							network := m.wifiNetworks[wifiIndex]
							if network.Security == "Open" {
								cmds = append(cmds, m.connectToWiFi(network.SSID, ""))
							} else {
								m.showWiFiPassword = true
								m.wifiPassword = ""
								m.selectedWiFiIndex = wifiIndex
							}
						}
					}
				}
			case systemSection:
				if cmd := m.executeSystemAction(m.selectedIndex); cmd != nil {
					cmds = append(cmds, cmd)
				}
			}
		case "backspace":
			if m.showDetails {
				m.showDetails = false
			}
		case "r":
			cmds = append(cmds, m.loadNetworkData())
		}
	case networkRefreshMsg:
		cmds = append(cmds, m.loadNetworkData(), m.startNetworkRefresh())
	case networkDataMsg:
		m.loading = false
		m.lastRefresh = time.Now()
		if msg.err != nil {
			m.message = fmt.Sprintf("Error loading network data: %v  (⩾﹏⩽)", msg.err)
		} else {
			m.interfaces = msg.interfaces
			m.wifiNetworks = msg.wifiNetworks
			m.networkStats = msg.stats
			m.message = ""
		}
	case wifiConnectMsg:
		m.connectingToWiFi = false
		if msg.err != nil {
			m.message = fmt.Sprintf("Failed to connect to %s: %v  (⩾﹏⩽)", msg.ssid, msg.err)
		} else {
			m.message = fmt.Sprintf("Connected to %s", msg.ssid)
			m.showWiFiPassword = false
			m.wifiPassword = ""
			// Refresh network data after successful connection
			cmds = append(cmds, m.loadNetworkData())
		}
	case systemUpdateCheckMsg:
		m.checkingUpgrades = false
		if m.checkSpinner != nil {
			m.checkSpinner.Stop()
			m.checkSpinner = nil
		}
		if msg.err != nil {
			m.message = fmt.Sprintf("Failed to check updates: %v  (⩾﹏⩽)", msg.err)
			// keep popup open to allow Esc
			m.upgradeCount = 0
			m.packageUpgradeCount = 0
			m.glimmyUpdatePending = false
		} else {
			// Store separate counts for packages and Glimmy
			m.packageUpgradeCount = msg.count
			m.glimmyUpdatePending = msg.glimmyUpdateNeeded
			m.upgradeCount = msg.count
			if msg.glimmyUpdateNeeded {
				m.upgradeCount++
			}
		}
	case systemUpgradeMsg:
		m.upgrading = false
		if m.upgradeSpinner != nil {
			m.upgradeSpinner.Stop()
			m.upgradeSpinner = nil
		}
		if msg.err != nil {
			m.message = fmt.Sprintf("Upgrade failed: %v  (⩾﹏⩽)", msg.err)
		} else if msg.glimmyUpdateErr != nil {
			InitializeRandomTitle()
			m.message = fmt.Sprintf("System packages upgraded successfully, but Glimmy update failed: %v", msg.glimmyUpdateErr)
		} else if msg.glimmyUpdated {
			InitializeRandomTitle()
			m.message = "Glimmy updated successfully! Please reboot to use the new version 	(o>◡<o)"
		} else {
			InitializeRandomTitle()
			m.message = "System packages upgraded successfully 	(o>◡<o)"
		}
		// Close popup and reset state
		m.showUpgradeConfirm = false
		m.upgradeCount = 0
		m.packageUpgradeCount = 0
		m.glimmyUpdatePending = false
	case AnimationTickMsg:
		if m.upgradeSpinner != nil {
			if tick := m.upgradeSpinner.Update(msg); tick != nil {
				cmds = append(cmds, tick)
			}
		}
		if m.checkSpinner != nil {
			if tick := m.checkSpinner.Update(msg); tick != nil {
				cmds = append(cmds, tick)
			}
		}
		if m.scanDots != nil {
			if tick := m.scanDots.Update(msg); tick != nil {
				cmds = append(cmds, tick)
			}
		}
	case systemActionMsg:
		switch msg.kind {
		case "turnOffScreen":
			if msg.err != nil {
				m.message = fmt.Sprintf("Failed to turn off screen: %v  (⩾﹏⩽)", msg.err)
			} else {
				InitializeRandomTitle()
				m.message = "Screen turned off. Press any key to wake it."
			}
		default:
			if msg.err != nil {
				m.message = fmt.Sprintf("System action failed: %v  (⩾﹏⩽)", msg.err)
			} else {
				m.message = "System action completed."
			}
		}
	case systemRebootMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Failed to reboot: %v  (⩾﹏⩽)", msg.err)
		} else {
			m.message = "Rebooting system..."
		}
	case systemShutdownMsg:
		if msg.err != nil {
			m.message = fmt.Sprintf("Failed to shutdown: %v  (⩾﹏⩽)", msg.err)
		} else {
			m.message = "Shutting down system..."
		}
	}

	if len(cmds) > 0 {
		return m, tea.Batch(cmds...)
	}
	return m, nil
}

// View implements tea.Model
func (m *SettingsModel) View() string {
	var s strings.Builder

	// Header with section tabs
	s.WriteString(m.renderSectionTabs())
	s.WriteString("\n\n")

	// Content based on current section
	switch m.currentSection {
	case networkSection:
		s.WriteString(m.renderNetworkSection())
	case systemSection:
		s.WriteString(m.renderSystemSection())
	case aboutSection:
		s.WriteString(m.renderAboutSection())
	}

	if m.message != "" {
		s.WriteString("\n")
		s.WriteString(m.styles.Error.Render(m.message))
	}

	// Footer with navigation hints
	var footerCmds []string
	switch m.currentSection {
	case networkSection:
		if m.showDetails {
			footerCmds = []string{"Enter: Toggle Interface", "Backspace: Back", "r: Refresh"}
		} else {
			footerCmds = []string{"Enter: Details", "↑↓: Navigate", "Tab: Switch Section", "r: Refresh"}
		}
	case systemSection:
		footerCmds = []string{"Enter: Run Action", "↑↓: Navigate", "Tab: Switch Section"}
	default:
		footerCmds = []string{"Tab: Switch Section"}
	}
	footerCmds = append(footerCmds, "q/Esc: Go Back")

	// If password popup active, overlay popup before footer
	content := s.String()
	if m.showWiFiPassword {
		content += "\n" + m.renderWiFiPasswordPopup()
	}
	if m.showUpgradeConfirm {
		content += "\n" + m.renderUpgradeConfirmPopup()
	}

	footer := NewFooter("SETTINGS", footerCmds)
	return footer.RenderAtBottom(content, m.windowWidth, m.windowHeight)
}

// renderSectionTabs renders the section navigation tabs
func (m *SettingsModel) renderSectionTabs() string {
	sections := []struct {
		name    string
		section settingsSection
	}{
		{"Network", networkSection},
		{"System", systemSection},
		{"About", aboutSection},
	}

	var tabs []string
	for _, section := range sections {
		if section.section == m.currentSection {
			tabs = append(tabs, m.settingsStyles.SelectedSectionTab.Render(section.name))
		} else {
			tabs = append(tabs, m.settingsStyles.SectionTab.Render(section.name))
		}
	}

	return strings.Join(tabs, "  ")
}

// renderNetworkSection renders the network management section
func (m *SettingsModel) renderNetworkSection() string {
	var s strings.Builder

	if m.loading {
		s.WriteString(m.styles.Info.Render("Loading network information..."))
		return s.String()
	}

	if m.showDetails && len(m.interfaces) > 0 {
		return m.renderInterfaceDetails()
	}

	// Network overview
	s.WriteString(m.settingsStyles.Title.Render("Network Interfaces"))
	s.WriteString("\n")

	// Network stats summary
	statsContent := fmt.Sprintf(
		"IP Address: %s  •  RX: %s  •  TX: %s",
		m.getCurrentIPAddress(),
		formatBytes(m.networkStats.TotalRXBytes),
		formatBytes(m.networkStats.TotalTXBytes),
	)
	s.WriteString(m.settingsStyles.StatsContainer.Render(statsContent))
	s.WriteString("\n\n")

	// Interface list
	if len(m.interfaces) == 0 && len(m.wifiNetworks) == 0 {
		s.WriteString(m.styles.Muted.Render("No network connections found"))
		return s.String()
	}

	// Separate ethernet interfaces for display
	ethernetInterfaces := []network.Interface{}
	for _, iface := range m.interfaces {
		if iface.Type == "ethernet" {
			ethernetInterfaces = append(ethernetInterfaces, iface)
		}
	}

	currentIndex := 0

	// Render Ethernet section
	if len(ethernetInterfaces) > 0 {
		s.WriteString(m.settingsStyles.Title.Render("Ethernet"))
		s.WriteString("\n")

		for _, iface := range ethernetInterfaces {
			m.renderInterface(&s, iface, currentIndex)
			currentIndex++
		}
		s.WriteString("\n")
	}

	// Render Wi-Fi section with available networks
	if len(m.wifiNetworks) > 0 {
		s.WriteString(m.settingsStyles.Title.Render("Wi-Fi Networks"))
		s.WriteString("\n")

		for _, network := range m.wifiNetworks {
			m.renderWiFiNetwork(&s, network, currentIndex)
			currentIndex++
		}
	} else {
		// Show scanning or no networks found
		s.WriteString(m.settingsStyles.Title.Render("Wi-Fi Networks"))
		s.WriteString("\n")
		scanning := "Scanning for networks" + m.scanDots.View()
		s.WriteString(m.styles.Muted.Render(scanning))
		s.WriteString("\n")
	}

	return s.String()
}

// getCurrentIPAddress returns a user-friendly current IP address
func (m *SettingsModel) getCurrentIPAddress() string {
	ipDisplay := "No IP assigned"
	for _, iface := range m.interfaces {
		if iface.State != "up" {
			continue
		}
		for _, ip := range iface.IPAddresses {
			// Skip IPv6 link-local and localhost addresses
			if strings.HasPrefix(ip, "fe80:") || strings.HasPrefix(ip, "::1") || ip == "127.0.0.1" {
				continue
			}
			ipDisplay = ip
			break
		}
		if ipDisplay != "No IP assigned" {
			break
		}
	}
	// Fallback: any non-loopback/non-link-local IP on any interface
	if ipDisplay == "No IP assigned" {
		for _, iface := range m.interfaces {
			for _, ip := range iface.IPAddresses {
				if strings.HasPrefix(ip, "fe80:") || strings.HasPrefix(ip, "::1") || ip == "127.0.0.1" {
					continue
				}
				ipDisplay = ip
				break
			}
			if ipDisplay != "No IP assigned" {
				break
			}
		}
	}
	return ipDisplay
}

// renderWiFiNetwork renders a single WiFi network
func (m *SettingsModel) renderWiFiNetwork(s *strings.Builder, network network.WiFiNetwork, index int) {
	// Interface item style
	var itemStyle lipgloss.Style
	var statusColor lipgloss.Style

	if index == m.selectedIndex {
		itemStyle = m.settingsStyles.SelectedInterfaceItem
		statusColor = lipgloss.NewStyle().Foreground(itemStyle.GetForeground())
	} else {
		itemStyle = m.settingsStyles.InterfaceItem
		if network.Connected {
			statusColor = m.settingsStyles.StatusActive
		} else {
			statusColor = m.settingsStyles.StatusInactive
		}
	}

	// Status indicator
	var statusIcon string
	if network.Connected {
		statusIcon = "●"
	} else {
		statusIcon = "○"
	}

	// Network info - show SSID, security, and signal strength
	var securityDisplay string
	if network.Security == "Open" {
		securityDisplay = "Open"
	} else {
		securityDisplay = "Secured"
	}

	// Signal strength indicator
	var signalDisplay string
	if network.SignalLevel >= -50 {
		signalDisplay = ":D" // Excellent
	} else if network.SignalLevel >= -60 {
		signalDisplay = ":)" // Good
	} else if network.SignalLevel >= -70 {
		signalDisplay = ":|" // Fair
	} else {
		signalDisplay = ":(" // Poor
	}

	var info string
	if index == m.selectedIndex {
		// When selected, let itemStyle handle all the styling
		info = fmt.Sprintf("%s %s (%s) %s",
			statusIcon,
			network.SSID,
			securityDisplay,
			signalDisplay,
		)
	} else {
		// When not selected, apply individual styling
		info = fmt.Sprintf("%s %s (%s) %s",
			statusColor.Render(statusIcon),
			network.SSID,
			securityDisplay,
			signalDisplay,
		)
	}

	s.WriteString(itemStyle.Render(info))
	s.WriteString("\n")
}

// renderInterface renders a single network interface
func (m *SettingsModel) renderInterface(s *strings.Builder, iface network.Interface, index int) {
	// Interface item style
	var itemStyle lipgloss.Style
	var statusColor lipgloss.Style

	if index == m.selectedIndex {
		itemStyle = m.settingsStyles.SelectedInterfaceItem
		// When selected, use the selected item's foreground color for status
		statusColor = lipgloss.NewStyle().Foreground(itemStyle.GetForeground())
	} else {
		itemStyle = m.settingsStyles.InterfaceItem
		// When not selected, use normal status colors
		if iface.State == "up" {
			statusColor = m.settingsStyles.StatusActive
		} else {
			statusColor = m.settingsStyles.StatusInactive
		}
	}

	// Status indicator
	var statusIcon string
	if iface.State == "up" {
		statusIcon = "●"
	} else {
		statusIcon = "○"
	}

	// Interface info - only show name and IP address (simplified for newbies)
	var ipDisplay string
	var userFriendlyIPs []string

	// Filter out technical IPv6 addresses, only show user-relevant IPv4 addresses
	for _, ip := range iface.IPAddresses {
		// Skip IPv6 link-local addresses (fe80::) and other nerdy addresses
		if !strings.HasPrefix(ip, "fe80:") && !strings.HasPrefix(ip, "::1") && ip != "127.0.0.1" {
			userFriendlyIPs = append(userFriendlyIPs, ip)
		}
	}

	if len(userFriendlyIPs) > 0 {
		ipDisplay = strings.Join(userFriendlyIPs, ", ")
	} else {
		ipDisplay = "No IP assigned"
	}

	var info string
	if index == m.selectedIndex {
		// When selected, let itemStyle handle all the styling
		info = fmt.Sprintf("%s %s - %s",
			statusIcon, // No color styling, let itemStyle handle it
			iface.Name,
			ipDisplay,
		)
	} else {
		// When not selected, apply individual styling
		info = fmt.Sprintf("%s %s - %s",
			statusColor.Render(statusIcon),
			iface.Name,
			ipDisplay,
		)
	}

	s.WriteString(itemStyle.Render(info))
	s.WriteString("\n")
}

// renderInterfaceDetails renders detailed view for a specific interface
func (m *SettingsModel) renderInterfaceDetails() string {
	if m.selectedInterface < 0 || m.selectedInterface >= len(m.interfaces) {
		return m.styles.Error.Render(`Invalid interface selected ¯\_(ツ)_/¯`)
	}

	iface := m.interfaces[m.selectedInterface]
	var s strings.Builder

	s.WriteString(m.settingsStyles.Title.Render(fmt.Sprintf("Interface: %s", iface.Name)))
	s.WriteString("\n\n")

	// Interface details in a bordered container
	var details strings.Builder

	// Convert technical type to user-friendly name
	friendlyType := "Unknown"
	switch iface.Type {
	case "ethernet":
		friendlyType = "Wired Connection"
	case "wifi":
		friendlyType = "Wireless Connection"
	}

	details.WriteString(fmt.Sprintf("%-15s %s\n", "Type:", friendlyType))
	details.WriteString(fmt.Sprintf("%-15s %s\n", "Status:", strings.ToUpper(iface.State[:1])+iface.State[1:]))

	// Filter IP addresses for user-friendly display
	var userFriendlyIPs []string
	for _, ip := range iface.IPAddresses {
		// Skip IPv6 link-local addresses and localhost
		if !strings.HasPrefix(ip, "fe80:") && !strings.HasPrefix(ip, "::1") && ip != "127.0.0.1" {
			userFriendlyIPs = append(userFriendlyIPs, ip)
		}
	}

	ipDisplay := "No IP assigned"
	if len(userFriendlyIPs) > 0 {
		ipDisplay = strings.Join(userFriendlyIPs, ", ")
	}

	details.WriteString(fmt.Sprintf("%-15s %s\n", "IP Addresses:", ipDisplay))
	details.WriteString(fmt.Sprintf("%-15s %s\n", "Data Received:", formatBytes(iface.RXBytes)))
	details.WriteString(fmt.Sprintf("%-15s %s\n", "Data Sent:", formatBytes(iface.TXBytes)))

	if iface.Type == "wifi" && iface.SSID != "" {
		details.WriteString(fmt.Sprintf("%-15s %s\n", "Network Name:", iface.SSID))
		details.WriteString(fmt.Sprintf("%-15s %d dBm\n", "Signal Strength:", iface.SignalLevel))
	}

	if iface.Type == "ethernet" && iface.Speed != "" {
		details.WriteString(fmt.Sprintf("%-15s %s\n", "Connection Speed:", iface.Speed))
	}

	s.WriteString(m.settingsStyles.DetailsContainer.Render(details.String()))

	// Action hint
	s.WriteString("\n\n")
	actionText := "Press Enter to enable"
	if iface.State == "up" {
		actionText = "Press Enter to disable"
	}
	s.WriteString(m.styles.Muted.Render(actionText))

	return s.String()
}

// renderSystemSection renders the system section
func (m *SettingsModel) renderSystemSection() string {
	var s strings.Builder
	actions := m.getSystemActions()

	s.WriteString(m.settingsStyles.Title.Render("System Settings"))
	s.WriteString("\n\n")

	if len(actions) == 0 {
		s.WriteString(m.styles.Muted.Render("No system actions available."))
		return s.String()
	}

	selected := m.selectedIndex
	if selected < 0 {
		selected = 0
	} else if selected >= len(actions) {
		selected = len(actions) - 1
	}

	for i, action := range actions {
		var title string
		var desc string
		if i == selected {
			title = action.title
			desc = m.styles.Muted.Render(" " + action.description)
		} else {
			title = " " + action.title
			desc = m.styles.DarkMuted.Render("  " + action.description)
		}

		// Pad each line to full width
		lines := []string{title, desc}
		for j, ln := range lines {
			pad := m.windowWidth - lipgloss.Width(ln) - 4
			if pad < 0 {
				pad = 0
			}
			lines[j] = ln + strings.Repeat(" ", pad)
		}

		block := strings.Join(lines, "\n")

		// Render with the appropriate style
		if i == selected {
			s.WriteString(m.settingsStyles.SelectedSystemSetting.Render(block))
		} else {
			s.WriteString(m.settingsStyles.SystemSetting.Render(block))
		}
		if i < len(actions)-1 {
			s.WriteString("\n")
		}
	}

	return s.String()
}

type systemAction struct {
	title       string
	description string
	cmd         func() tea.Cmd
}

func (m *SettingsModel) getSystemActions() []systemAction {
	return []systemAction{
		{
			title:       "󰚰 Update System",
			description: "Check for updates and optionally upgrade Glimmy and all packages",
			cmd: func() tea.Cmd {
				m.showUpgradeConfirm = true
				m.checkingUpgrades = true
				m.upgrading = false
				m.upgradeCount = 0
				// Start spinner while checking for updates
				m.checkSpinner = NewAnimation(SpinnerFrames(), 12)
				var tick tea.Cmd
				if t := m.checkSpinner.Start(); t != nil {
					tick = t
				}
				return tea.Batch(tick, m.checkSystemUpdates())
			},
		},
		{
			title:       "󰒲 Turn Off Screen",
			description: "Blank the console display until the next key press",
			cmd: func() tea.Cmd {
				return m.turnOffScreen()
			},
		},
		{
			title:       " Reboot System",
			description: "Restart your server",
			cmd: func() tea.Cmd {
				return m.rebootSystem()
			},
		},
		{
			title:       " Shutdown System",
			description: "Power off your server",
			cmd: func() tea.Cmd {
				return m.shutdownSystem()
			},
		},
	}
}

func (m *SettingsModel) executeSystemAction(index int) tea.Cmd {
	actions := m.getSystemActions()
	if len(actions) == 0 || index < 0 || index >= len(actions) {
		return nil
	}
	if actions[index].cmd == nil {
		return nil
	}
	return actions[index].cmd()
}

func (m *SettingsModel) turnOffScreen() tea.Cmd {
	return func() tea.Msg {
		if m.systemManager == nil {
			return systemActionMsg{kind: "turnOffScreen", err: fmt.Errorf("system manager unavailable")}
		}
		err := m.systemManager.TurnOffScreen()
		return systemActionMsg{kind: "turnOffScreen", err: err}
	}
}

func (m *SettingsModel) rebootSystem() tea.Cmd {
	return func() tea.Msg {
		if m.systemManager == nil {
			return systemRebootMsg{err: fmt.Errorf("system manager unavailable")}
		}
		err := m.systemManager.Reboot()
		return systemRebootMsg{err: err}
	}
}

func (m *SettingsModel) shutdownSystem() tea.Cmd {
	return func() tea.Msg {
		if m.systemManager == nil {
			return systemShutdownMsg{err: fmt.Errorf("system manager unavailable")}
		}
		err := m.systemManager.Shutdown()
		return systemShutdownMsg{err: err}
	}
}

func (m *SettingsModel) checkSystemUpdates() tea.Cmd {
	return func() tea.Msg {
		if m.systemManager == nil {
			return systemUpdateCheckMsg{count: 0, glimmyUpdateNeeded: false, err: fmt.Errorf("system manager unavailable")}
		}

		// Check for APK package updates
		count, err := m.systemManager.GetUpgradablePackageCount()
		if err != nil {
			return systemUpdateCheckMsg{count: 0, glimmyUpdateNeeded: false, err: err}
		}

		// Check for Glimmy updates
		glimmyUpdateNeeded, _, glimmyErr := m.systemManager.CheckGlimmyUpdate()
		if glimmyErr != nil {
			// Don't fail the whole check if Glimmy check fails
			glimmyUpdateNeeded = false
		}

		return systemUpdateCheckMsg{count: count, glimmyUpdateNeeded: glimmyUpdateNeeded, err: nil}
	}
}

func (m *SettingsModel) upgradeAllPackages() tea.Cmd {
	return func() tea.Msg {
		if m.systemManager == nil {
			return systemUpgradeMsg{err: fmt.Errorf("system manager unavailable")}
		}

		// First upgrade system packages
		err := m.systemManager.UpgradeAllPackages()
		if err != nil {
			return systemUpgradeMsg{err: err}
		}

		// Then try to update Glimmy itself
		glimmyErr := m.systemManager.UpdateGlimmy()
		if glimmyErr != nil {
			// Don't fail the whole operation if Glimmy update fails
			// Just note it in the message
			return systemUpgradeMsg{err: nil, glimmyUpdateErr: glimmyErr}
		}

		return systemUpgradeMsg{err: nil, glimmyUpdated: true}
	}
}

// renderAboutSection renders the about section
func (m *SettingsModel) renderAboutSection() string {
	var s strings.Builder
	s.WriteString(m.settingsStyles.Title.Render("About Glimmy"))
	s.WriteString("\n")
	s.WriteString("Glimmy - A glimmer of hope for your homelab\n")
	s.WriteString("Built with <3 on top of Alpine Linux\n\n")
	return s.String()
}

// loadNetworkData loads network interfaces and stats
func (m *SettingsModel) loadNetworkData() tea.Cmd {
	return func() tea.Msg {
		interfaces, err := m.networkManager.GetInterfaces()
		if err != nil {
			return networkDataMsg{err: err}
		}

		// Scan for WiFi networks
		wifiNetworks, wifiErr := m.networkManager.ScanWiFiNetworks()
		if wifiErr != nil {
			// Don't fail completely if WiFi scan fails, just log it
			wifiNetworks = []network.WiFiNetwork{}
		}

		stats, err := m.networkManager.GetNetworkStats()
		if err != nil {
			return networkDataMsg{interfaces: interfaces, wifiNetworks: wifiNetworks, err: err}
		}

		return networkDataMsg{
			interfaces:   interfaces,
			wifiNetworks: wifiNetworks,
			stats:        stats,
		}
	}
}

// startNetworkRefresh starts the network data refresh timer
func (m *SettingsModel) startNetworkRefresh() tea.Cmd {
	return tea.Tick(time.Second*10, func(time.Time) tea.Msg {
		return networkRefreshMsg{}
	})
}

// toggleInterface toggles the state of a network interface
func (m *SettingsModel) toggleInterface(interfaceName string, up bool) tea.Cmd {
	return func() tea.Msg {
		err := m.networkManager.SetInterfaceState(interfaceName, up)
		if err != nil {
			return networkDataMsg{err: fmt.Errorf("failed to toggle interface %s: %w", interfaceName, err)}
		}
		// Reload data after state change
		time.Sleep(time.Millisecond * 500) // Brief delay for state to propagate
		return networkRefreshMsg{}
	}
}

// formatBytes formats bytes in human readable format
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// connectToWiFi initiates a WiFi connection
func (m *SettingsModel) connectToWiFi(ssid, password string) tea.Cmd {
	return func() tea.Msg {
		m.connectingToWiFi = true
		err := m.networkManager.ConnectToWiFi(ssid, password)
		if err != nil {
			return wifiConnectMsg{ssid: ssid, err: err}
		}
		return wifiConnectMsg{ssid: ssid, err: nil}
	}
}

// renderWiFiPasswordPopup renders the password input popup for secured WiFi networks
func (m *SettingsModel) renderWiFiPasswordPopup() string {
	// Basic popup styling using existing styles (reuse DetailsContainer for border)
	if m.selectedWiFiIndex < 0 || m.selectedWiFiIndex >= len(m.wifiNetworks) {
		return m.styles.Error.Render("No WiFi network selected")
	}

	network := m.wifiNetworks[m.selectedWiFiIndex]
	var b strings.Builder
	b.WriteString("\n\n")
	title := fmt.Sprintf(" Connect to %s", network.SSID)
	b.WriteString(m.settingsStyles.Title.Render(title))
	b.WriteString("\n")

	// Mask password
	masked := strings.Repeat("*", len(m.wifiPassword))
	if len(masked) == 0 && !m.connectingToWiFi {
		masked = "(enter password)"
	}

	var body strings.Builder
	body.WriteString(fmt.Sprintf("Security: %s\n", network.Security))
	body.WriteString(fmt.Sprintf("Signal: %d dBm\n\n", network.SignalLevel))
	if m.connectingToWiFi {
		body.WriteString(m.styles.Info.Render("Connecting..."))
		body.WriteString("\n")
	}
	body.WriteString(fmt.Sprintf("Password: %s\n", masked))
	body.WriteString(m.styles.Muted.Render("Enter: Connect  Esc: Cancel  Backspace: Delete"))

	popup := m.settingsStyles.DetailsContainer.Render(body.String())
	b.WriteString(popup)
	return b.String()
}

// renderUpgradeConfirmPopup renders the confirmation popup for system upgrades
func (m *SettingsModel) renderUpgradeConfirmPopup() string {
	var b strings.Builder
	title := "System Update"
	b.WriteString("\n\n")
	b.WriteString(" " + m.settingsStyles.Title.Render(title))
	b.WriteString("\n")
	var body strings.Builder
	if m.checkingUpgrades {
		spin := ""
		if m.checkSpinner != nil {
			spin = m.checkSpinner.View() + " "
		}
		body.WriteString(m.styles.Info.Render(spin + "Checking for updates..."))
		body.WriteString("\n")
	} else {
		// Show separate counts for packages and Glimmy
		if m.packageUpgradeCount > 0 {
			body.WriteString(fmt.Sprintf("System packages to upgrade: %d\n", m.packageUpgradeCount))
		}
		if m.glimmyUpdatePending {
			body.WriteString("Glimmy update available\n")
		}
		if m.packageUpgradeCount == 0 && !m.glimmyUpdatePending {
			body.WriteString("No updates available\n")
		}
		body.WriteString("\n")
	}

	if m.upgrading {
		spin := ""
		if m.upgradeSpinner != nil {
			spin = m.upgradeSpinner.View() + " "
		}
		body.WriteString(m.styles.Info.Render(spin + "Upgrading packages..."))
		body.WriteString("\n")
	}

	// Instructions
	if !m.upgrading {
		if !m.checkingUpgrades {
			if m.upgradeCount > 0 {
				body.WriteString(m.styles.Muted.Render("Enter: Upgrade  Esc: Cancel"))
			} else {
				body.WriteString(m.styles.Muted.Render("Esc: Close"))
			}
		} else {
			body.WriteString(m.styles.Muted.Render("Please wait... Esc: Cancel"))
		}
	}

	popup := m.settingsStyles.DetailsContainer.Render(body.String())
	b.WriteString(popup)
	return b.String()
}
