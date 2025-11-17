// Package system provides system information and management functionality for Glimmy
//
// This package handles system-level operations including resource monitoring,
// system information gathering, and basic system administration tasks (•̀ᴗ•́)و
package system

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/zephyrdassouli/glimmy/internal/network"
)

// Helper function to check if a directory exists
func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// Info represents system information
type Info struct {
	Hostname     string             `json:"hostname"`
	OS           string             `json:"os"`
	Architecture string             `json:"architecture"`
	Kernel       string             `json:"kernel"`
	Uptime       time.Duration      `json:"uptime"`
	LoadAverages []float64          `json:"load_averages"`
	Memory       MemoryInfo         `json:"memory"`
	Disk         []DiskInfo         `json:"disk"`
	Network      []NetworkInterface `json:"network"`
	Power        PowerInfo          `json:"power"`
}

// MemoryInfo represents memory usage information
type MemoryInfo struct {
	Total       uint64  `json:"total"`        // Total memory in bytes
	Available   uint64  `json:"available"`    // Available memory in bytes
	Used        uint64  `json:"used"`         // Used memory in bytes
	Cached      uint64  `json:"cached"`       // Cached memory in bytes
	UsedPercent float64 `json:"used_percent"` // Memory usage percentage
}

// DiskInfo represents disk usage information
type DiskInfo struct {
	Device      string  `json:"device"`
	Mountpoint  string  `json:"mountpoint"`
	FileSystem  string  `json:"filesystem"`
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	UsedPercent float64 `json:"used_percent"`
}

// NetworkInterface represents network interface information
type NetworkInterface struct {
	Name       string   `json:"name"`
	Addresses  []string `json:"addresses"`
	MACAddress string   `json:"mac_address"`
	Status     string   `json:"status"`
	RXBytes    uint64   `json:"rx_bytes"`
	TXBytes    uint64   `json:"tx_bytes"`
}

// PowerInfo represents power consumption information
type PowerInfo struct {
	EstimatedWatts float64 `json:"estimated_watts"` // Estimated power consumption in watts
	Source         string  `json:"source"`          // Source of power information (e.g., "battery", "acpi", "estimated")
	Available      bool    `json:"available"`       // Whether power information is available
}

// Manager handles system operations
type Manager struct{}

// NewManager creates a new system manager instance
func NewManager() *Manager {
	return &Manager{}
}

// GetInfo returns comprehensive system information
func (m *Manager) GetInfo() (*Info, error) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown o_O"
	}

	uptime, err := m.getUptime()
	if err != nil {
		uptime = 0
	}

	loadAvg, err := m.getLoadAverages()
	if err != nil {
		loadAvg = []float64{0, 0, 0}
	}

	memory, err := m.getMemoryInfo()
	if err != nil {
		memory = MemoryInfo{}
	}

	kernel, err := m.getKernelVersion()
	if err != nil {
		kernel = "unknown"
	}

	// Gather disk info
	disks := []DiskInfo{}
	mountsFile, err := os.Open("/proc/self/mounts")
	if err == nil {
		defer mountsFile.Close()
		scanner := bufio.NewScanner(mountsFile)
		// Map device -> largest partition info
		deviceMap := make(map[string]DiskInfo)
		// List of pseudo/virtual filesystems to ignore
		ignoreFS := map[string]bool{
			"tmpfs": true, "devtmpfs": true, "proc": true, "sysfs": true, "cgroup": true, "cgroup2": true,
			"overlay": true, "squashfs": true, "ramfs": true, "debugfs": true, "securityfs": true,
			"pstore": true, "efivarfs": true, "mqueue": true, "hugetlbfs": true, "configfs": true,
			"fusectl": true, "fuse": true, "autofs": true, "binfmt_misc": true, "devpts": true,
		}
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) < 3 {
				continue
			}
			device := fields[0]
			mountpoint := fields[1]
			fsType := fields[2]
			// Ignore pseudo/virtual filesystems and non-block devices
			if ignoreFS[fsType] || strings.HasPrefix(device, "proc") || strings.HasPrefix(device, "sys") || strings.HasPrefix(device, "tmpfs") || strings.HasPrefix(device, "cgroup") || strings.HasPrefix(device, "overlay") {
				continue
			}
			// Only consider /dev/* block devices
			if !strings.HasPrefix(device, "/dev/") {
				continue
			}
			var stat syscall.Statfs_t
			if err := syscall.Statfs(mountpoint, &stat); err == nil {
				total := stat.Blocks * uint64(stat.Bsize)
				free := stat.Bfree * uint64(stat.Bsize)
				avail := stat.Bavail * uint64(stat.Bsize)
				used := total - free
				usedPercent := 0.0
				if total > 0 {
					usedPercent = float64(used) / float64(total) * 100
				}
				info := DiskInfo{
					Device:      device,
					Mountpoint:  mountpoint,
					FileSystem:  fsType,
					Total:       total,
					Used:        used,
					Available:   avail,
					UsedPercent: usedPercent,
				}
				// Only keep the largest partition for each device
				if prev, ok := deviceMap[device]; !ok || info.Total > prev.Total {
					deviceMap[device] = info
				}
			}
		}
		// Collect only the largest partition per device
		for _, info := range deviceMap {
			disks = append(disks, info)
		}
	}

	// Gather power info
	power, err := m.getPowerInfo()
	if err != nil {
		power = PowerInfo{Available: false}
	}

	// Gather network info
	networkInterfaces, err := m.getNetworkInfo()
	if err != nil {
		networkInterfaces = []NetworkInterface{}
	}

	return &Info{
		Hostname:     hostname,
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		Kernel:       kernel,
		Uptime:       uptime,
		LoadAverages: loadAvg,
		Memory:       memory,
		Disk:         disks,
		Network:      networkInterfaces,
		Power:        power,
	}, nil
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// getUptime returns system uptime
func (m *Manager) getUptime() (time.Duration, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}

	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return 0, fmt.Errorf("invalid uptime data")
	}

	uptimeSeconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}

	return time.Duration(uptimeSeconds) * time.Second, nil
}

// getLoadAverages returns system load averages
func (m *Manager) getLoadAverages() ([]float64, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil, err
	}

	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return nil, fmt.Errorf("invalid loadavg data")
	}

	var loads []float64
	for i := 0; i < 3; i++ {
		load, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return nil, err
		}
		loads = append(loads, load)
	}

	return loads, nil
}

// getMemoryInfo returns memory usage information
func (m *Manager) getMemoryInfo() (MemoryInfo, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryInfo{}, err
	}
	defer file.Close()

	memInfo := make(map[string]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		// Convert from KB to bytes
		memInfo[key] = value * 1024
	}

	if err := scanner.Err(); err != nil {
		return MemoryInfo{}, err
	}

	total := memInfo["MemTotal"]
	available := memInfo["MemAvailable"]
	if available == 0 {
		// Fallback calculation for older kernels
		free := memInfo["MemFree"]
		buffers := memInfo["Buffers"]
		cached := memInfo["Cached"]
		available = free + buffers + cached
	}

	used := total - available
	var usedPercent float64
	if total > 0 {
		usedPercent = float64(used) / float64(total) * 100
	}

	return MemoryInfo{
		Total:       total,
		Available:   available,
		Used:        used,
		Cached:      memInfo["Cached"],
		UsedPercent: usedPercent,
	}, nil
}

// getKernelVersion returns the kernel version
func (m *Manager) getKernelVersion() (string, error) {
	var utsname syscall.Utsname
	if err := syscall.Uname(&utsname); err != nil {
		return "", err
	}

	// Convert C string to Go string
	release := make([]byte, 0, len(utsname.Release))
	for _, b := range utsname.Release {
		if b == 0 {
			break
		}
		release = append(release, byte(b))
	}

	return string(release), nil
}

// getPowerInfo returns power consumption information
func (m *Manager) getPowerInfo() (PowerInfo, error) {
	// Try different methods to get power information, in order of preference

	// Method 1: Try to read from ACPI battery information
	if info, err := m.getPowerFromACPI(); err == nil && info.Available {
		return info, nil
	}

	// Method 2: Try to read from power supply subsystem
	if info, err := m.getPowerFromSysfs(); err == nil && info.Available {
		return info, nil
	}

	// Method 3: Estimate power based on CPU usage and system characteristics
	if info, err := m.estimatePowerFromCPU(); err == nil {
		return info, nil
	}

	return PowerInfo{Available: false}, fmt.Errorf("no power information available")
}

// getPowerFromACPI tries to get power info from ACPI
func (m *Manager) getPowerFromACPI() (PowerInfo, error) {
	// Check for battery information in /proc/acpi/battery/
	batteryDirs, err := os.ReadDir("/proc/acpi/battery")
	if err != nil {
		return PowerInfo{Available: false}, err
	}

	for _, dir := range batteryDirs {
		if !dir.IsDir() {
			continue
		}

		// Try to read power_now from this battery
		statePath := fmt.Sprintf("/proc/acpi/battery/%s/state", dir.Name())
		data, err := os.ReadFile(statePath)
		if err != nil {
			continue
		}

		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.Contains(line, "present rate:") {
				fields := strings.Fields(line)
				if len(fields) >= 3 {
					if watts, err := strconv.ParseFloat(fields[2], 64); err == nil {
						return PowerInfo{
							EstimatedWatts: watts / 1000, // Convert mW to W
							Source:         "acpi",
							Available:      true,
						}, nil
					}
				}
			}
		}
	}

	return PowerInfo{Available: false}, fmt.Errorf("no ACPI power info")
}

// getPowerFromSysfs tries to get power info from sysfs power_supply
func (m *Manager) getPowerFromSysfs() (PowerInfo, error) {
	// Check /sys/class/power_supply for power information
	entries, err := os.ReadDir("/sys/class/power_supply")
	if err != nil {
		return PowerInfo{Available: false}, err
	}

	for _, entry := range entries {
		basePath := fmt.Sprintf("/sys/class/power_supply/%s", entry.Name())

		// Try to read power_now (in microwatts)
		if data, err := os.ReadFile(basePath + "/power_now"); err == nil {
			if powerMicroW, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
				return PowerInfo{
					EstimatedWatts: powerMicroW / 1000000, // Convert µW to W
					Source:         "sysfs",
					Available:      true,
				}, nil
			}
		}

		// Try voltage_now and current_now if power_now is not available
		voltagePath := basePath + "/voltage_now"
		currentPath := basePath + "/current_now"

		voltageData, vErr := os.ReadFile(voltagePath)
		currentData, cErr := os.ReadFile(currentPath)

		if vErr == nil && cErr == nil {
			voltage, vParseErr := strconv.ParseFloat(strings.TrimSpace(string(voltageData)), 64)
			current, cParseErr := strconv.ParseFloat(strings.TrimSpace(string(currentData)), 64)

			if vParseErr == nil && cParseErr == nil {
				// voltage_now is in microvolts, current_now is in microamps
				// Power = V * I, convert to watts
				watts := (voltage * current) / 1000000000000 // µV * µA = pW, convert to W
				return PowerInfo{
					EstimatedWatts: watts,
					Source:         "sysfs",
					Available:      true,
				}, nil
			}
		}
	}

	return PowerInfo{Available: false}, fmt.Errorf("no sysfs power info")
}

// estimatePowerFromCPU estimates power consumption based on CPU usage
func (m *Manager) estimatePowerFromCPU() (PowerInfo, error) {
	// Read CPU stats to calculate usage
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return PowerInfo{Available: false}, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) < 1 {
		return PowerInfo{Available: false}, fmt.Errorf("invalid /proc/stat format")
	}

	// Parse the first line (overall CPU stats)
	fields := strings.Fields(lines[0])
	if len(fields) < 8 || fields[0] != "cpu" {
		return PowerInfo{Available: false}, fmt.Errorf("invalid CPU line format")
	}

	// Parse CPU times
	var totalTime, idleTime uint64
	for i := 1; i < len(fields); i++ {
		val, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			continue
		}
		totalTime += val
		if i == 4 { // idle time is the 4th field (index 4)
			idleTime = val
		}
	}

	if totalTime == 0 {
		return PowerInfo{Available: false}, fmt.Errorf("could not calculate CPU usage")
	}

	// Calculate CPU usage percentage
	cpuUsage := float64(totalTime-idleTime) / float64(totalTime) * 100

	// Base power consumption estimates (very rough approximations)
	basePower := 5.0    // Base system power (watts)
	maxCPUPower := 25.0 // Maximum additional CPU power (watts)

	// Estimate power based on CPU usage
	estimatedWatts := basePower + (cpuUsage/100.0)*maxCPUPower

	return PowerInfo{
		EstimatedWatts: estimatedWatts,
		Source:         "estimated",
		Available:      true,
	}, nil
}

// ------------

// FormatPower formats power consumption into human-readable format
func FormatPower(info PowerInfo) string {
	if !info.Available {
		return "Unknown"
	}

	switch info.Source {
	case "acpi":
		return fmt.Sprintf("%.1fW (Battery)", info.EstimatedWatts)
	case "sysfs":
		return fmt.Sprintf("%.1fW (Hardware)", info.EstimatedWatts)
	case "estimated":
		return fmt.Sprintf("~%.1fW (Estimated)", info.EstimatedWatts)
	default:
		return fmt.Sprintf("%.1fW", info.EstimatedWatts)
	}
}

// FormatBytes formats bytes into human-readable format
func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB", "PB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// FormatDuration formats duration into human-readable format
func FormatDuration(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else {
		return fmt.Sprintf("%dm", minutes)
	}
}

// TurnOffScreen attempts to blank the primary console display until the next key press.
func (m *Manager) TurnOffScreen() error {
	if err := blankScreenWithSetterm(); err != nil {
		return fmt.Errorf("unable to turn off screen: %w", err)
	}

	return nil
}

// It uses setterm to instruct the active virtual terminal to blank immediately
func blankScreenWithSetterm() error {
	if _, err := exec.LookPath("setterm"); err != nil {
		return fmt.Errorf("setterm not available: %w", err)
	}

	var errs []error
	for _, path := range []string{"/dev/tty0", "/dev/console"} {
		tty, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			errs = append(errs, fmt.Errorf("open %s: %w", path, err))
			continue
		}

		cmd := exec.Command("setterm", "-blank", "force")
		cmd.Env = append(os.Environ(), "TERM=linux")
		cmd.Stdin = tty
		cmd.Stdout = tty
		cmd.Stderr = tty

		runErr := cmd.Run()
		closeErr := tty.Close()
		if closeErr != nil {
			errs = append(errs, fmt.Errorf("close %s: %w", path, closeErr))
		}
		if runErr == nil {
			return nil
		}
		errs = append(errs, fmt.Errorf("setterm blank on %s: %w", path, runErr))
	}

	if len(errs) == 0 {
		return fmt.Errorf("no console devices available for setterm blanking")
	}

	return errors.Join(errs...)
}

// getNetworkInfo retrieves network interface information using network.Manager
func (m *Manager) getNetworkInfo() ([]NetworkInterface, error) {
	netMgr := network.NewManager()
	interfaces, err := netMgr.GetInterfaces()
	if err != nil {
		return nil, err
	}

	var result []NetworkInterface
	for _, iface := range interfaces {
		// Convert network.Interface to system.NetworkInterface
		result = append(result, NetworkInterface{
			Name:       iface.Name,
			Addresses:  iface.IPAddresses,
			MACAddress: iface.MACAddress,
			Status:     iface.State,
			RXBytes:    iface.RXBytes,
			TXBytes:    iface.TXBytes,
		})
	}

	return result, nil
}

// GetNetworkInfo retrieves network interface information (public wrapper)
func (m *Manager) GetNetworkInfo() ([]NetworkInterface, error) {
	return m.getNetworkInfo()
}

// GetPrimaryNetworkInterface returns the primary/active network interface
func (m *Manager) GetPrimaryNetworkInterface() (*NetworkInterface, error) {
	netMgr := network.NewManager()
	primaryIface, err := netMgr.GetPrimaryInterface()
	if err != nil {
		return nil, err
	}

	// Convert network.Interface to system.NetworkInterface
	result := &NetworkInterface{
		Name:       primaryIface.Name,
		Addresses:  primaryIface.IPAddresses,
		MACAddress: primaryIface.MACAddress,
		Status:     primaryIface.State,
		RXBytes:    primaryIface.RXBytes,
		TXBytes:    primaryIface.TXBytes,
	}

	return result, nil
}

// GetUpgradablePackageCount updates APK indexes and returns the number of packages that can be upgraded
func (m *Manager) GetUpgradablePackageCount() (int, error) {
	// Ensure apk is available
	if _, err := exec.LookPath("apk"); err != nil {
		return 0, fmt.Errorf("apk not available: %w", err)
	}

	// Update repository index first
	upd := exec.Command("apk", "update")
	upd.Stdout = nil
	upd.Stderr = nil
	if err := upd.Run(); err != nil {
		return 0, fmt.Errorf("apk update failed: %w", err)
	}

	// List upgradable packages
	// `apk list -u` prints one line per upgradable package
	// Example: busybox-1.36.1-r29 x86_64 {busybox} (GPL-2.0-only) [installed: 1.36.1-r28] -- Size: 1.6 MB
	// We just count lines.
	cmd := exec.Command("apk", "list", "-u")
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("apk list -u failed: %w", err)
	}
	count := 0
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		// Filter warnings or non-package lines just in case
		if strings.HasPrefix(line, "WARNING:") || strings.HasPrefix(line, "fetch ") {
			continue
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return count, nil
}

// UpgradeAllPackages performs a system-wide upgrade of all packages on Alpine Linux.
func (m *Manager) UpgradeAllPackages() error {
	if _, err := exec.LookPath("apk"); err != nil {
		return fmt.Errorf("apk not available: %w", err)
	}
	// Use `apk upgrade -a` to upgrade all packages to the latest available version
	cmd := exec.Command("apk", "upgrade", "-a")
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("apk upgrade failed: %w", err)
	}
	return nil
}

// CheckGlimmyUpdate checks if a new version of Glimmy is available
func (m *Manager) CheckGlimmyUpdate() (bool, string, error) {
	// Check if git is available
	if _, err := exec.LookPath("git"); err != nil {
		return false, "", fmt.Errorf("git not available: %w", err)
	}

	// Get current git commit hash if we're in a git repo
	currentHash := ""
	repoDir := "/usr/local/src/glimmy"
	if dirExists(repoDir + "/.git") {
		// Update remote refs to get latest info without downloading files
		fetchCmd := exec.Command("git", "-C", repoDir, "fetch", "origin", "main")
		fetchCmd.Stdout = nil
		fetchCmd.Stderr = nil
		_ = fetchCmd.Run() // Ignore errors, we'll still try to get current hash

		// Get current local commit
		cmd := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD")
		if out, err := cmd.Output(); err == nil {
			currentHash = strings.TrimSpace(string(out))
		}
	}

	// Fetch latest commit from remote
	cmd := exec.Command("git", "ls-remote", "https://github.com/zephyrdassouli/glimmy.git", "refs/heads/main")
	out, err := cmd.Output()
	if err != nil {
		return false, "", fmt.Errorf("failed to check remote repository: %w", err)
	}

	// Parse the remote hash
	remoteHash := strings.Fields(string(out))[0]

	// If we don't have a current hash or they differ, update is available
	if currentHash == "" || currentHash != remoteHash {
		return true, remoteHash, nil
	}

	return false, remoteHash, nil
}

// UpdateGlimmy checks for and installs Glimmy updates from the git repository
func (m *Manager) UpdateGlimmy() error {
	// First check if update is needed
	needsUpdate, _, err := m.CheckGlimmyUpdate()
	if err != nil {
		return fmt.Errorf("failed to check for updates: %w", err)
	}

	if !needsUpdate {
		return nil // Already up to date
	}

	// Check if git is available
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git not available: %w", err)
	}

	// Determine the installation directory (where glimmy binary is located)
	glimmyPath, err := exec.LookPath("glimmy")
	if err != nil {
		return fmt.Errorf("glimmy binary not found in PATH: %w", err)
	}

	// Create temporary directory for update
	tempDir := "/tmp/glimmy-update"
	if err := exec.Command("rm", "-rf", tempDir).Run(); err != nil {
		return fmt.Errorf("failed to clean temp directory: %w", err)
	}

	// Clone the repository
	cloneCmd := exec.Command("git", "clone", "--depth", "1", "--branch", "main",
		"https://github.com/zephyrdassouli/glimmy.git", tempDir)
	cloneCmd.Stdout = nil
	cloneCmd.Stderr = nil
	if err := cloneCmd.Run(); err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	// Build the new version
	buildCmd := exec.Command("make", "build")
	buildCmd.Dir = tempDir
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if err := buildCmd.Run(); err != nil {
		exec.Command("rm", "-rf", tempDir).Run()
		return fmt.Errorf("failed to build update: %w", err)
	}

	// Check if new binary was created
	newBinaryPath := tempDir + "/bin/glimmy"
	if _, err := os.Stat(newBinaryPath); err != nil {
		exec.Command("rm", "-rf", tempDir).Run()
		return fmt.Errorf("build did not produce binary: %w", err)
	}

	// Replace the current binary (requires root privileges)
	if err := exec.Command("cp", newBinaryPath, glimmyPath).Run(); err != nil {
		exec.Command("rm", "-rf", tempDir).Run()
		return fmt.Errorf("failed to replace binary: %w", err)
	}

	// Ensure executable permissions
	if err := exec.Command("chmod", "+x", glimmyPath).Run(); err != nil {
		return fmt.Errorf("failed to set executable permission: %w", err)
	}

	// Keep the git repository at /usr/local/src/glimmy for future version checks
	repoDir := "/usr/local/src/glimmy"
	exec.Command("rm", "-rf", repoDir).Run()
	if err := exec.Command("mkdir", "-p", "/usr/local/src").Run(); err == nil {
		exec.Command("mv", tempDir, repoDir).Run()
	} else {
		// If we can't keep it, just clean up
		exec.Command("rm", "-rf", tempDir).Run()
	}

	return nil
}

// Reboot performs a system reboot
func (m *Manager) Reboot() error {
	if _, err := exec.LookPath("reboot"); err != nil {
		return fmt.Errorf("reboot command not available: %w", err)
	}
	cmd := exec.Command("reboot")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("reboot failed: %w", err)
	}
	return nil
}

// Shutdown performs a system shutdown
func (m *Manager) Shutdown() error {
	if _, err := exec.LookPath("poweroff"); err != nil {
		return fmt.Errorf("poweroff command not available: %w", err)
	}
	cmd := exec.Command("poweroff")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("shutdown failed: %w", err)
	}
	return nil
}
