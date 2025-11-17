// Package ui/messages defines message types for inter-component communication in the UI
package ui

import (
	"os"
	"os/exec"

	"github.com/zephyrdassouli/glimmy/internal/system"
)

// Screen represents different application screens
type Screen int

const (
	MainMenuScreen Screen = iota
	LaunchContainerScreen
	ViewContainersScreen
	DeployTemplateScreen
	SystemInfoScreen
)

// Custom message types for system info
type systemInfoLoadedMsg struct {
	systemInfo *system.Info
	err        error
}

// Custom message types for container launch progress
type progressMsg struct {
	step     string
	progress float64
}

type launchCompleteMsg struct {
	success bool
	message string
}

// Message for showing 100% completion before final exit
type deploymentCompleteMsg struct {
	success bool
	message string
}

// Message for running containers loaded
type runningContainersLoadedMsg struct {
	runningApps map[string]bool
}

// Message for app stop completion
type appStopCompleteMsg struct {
	appName     string
	success     bool
	runningApps map[string]bool
}

// Message for app reset completion
type appResetCompleteMsg struct {
	appName     string
	success     bool
	runningApps map[string]bool
}

// Message to refresh running containers periodically
type refreshContainersMsg struct{}

// Message to refresh logs periodically
type logRefreshMsg struct{}

// terminalExitMsg is emitted when an embedded terminal requests exit via 'exit'
type terminalExitMsg struct{}

// Messages used for streaming command output
// PTY lifecycle and streaming messages
type ptyStartedMsg struct {
	ptmx *os.File
	cmd  *exec.Cmd
	err  error
}

type ptyDataMsg struct {
	data string
}

type ptyClosedMsg struct {
	err error
}

// Message for the cool ass matrix animation frame update
type matrixFrameMsg struct{}

// Message sent periodically to refresh network data
type networkRefreshMsg struct{}

// Message for system settings actions
type systemActionMsg struct {
	kind string
	err  error
}

// Message for system update checks
type systemUpdateCheckMsg struct {
	count              int
	glimmyUpdateNeeded bool
	err                error
}

// Message for system upgrade actions
type systemUpgradeMsg struct {
	err             error
	glimmyUpdated   bool
	glimmyUpdateErr error
}

// WiFi connection message types
type wifiConnectMsg struct {
	ssid string
	err  error
}

// System power action message types
type systemRebootMsg struct {
	err error
}

type systemShutdownMsg struct {
	err error
}
