// Package network provides network management functionality for Glimmy
//
// This package handles network interface management using standard Linux tools (@•́ ヮ •̀@)
package network

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Manager handles network operations using standard Linux tools
type Manager struct {
	// No fields needed for now, but can be extended later
}

// Interface represents a network interface
type Interface struct {
	Name        string    `json:"name"`
	Type        string    `json:"type"`  // ethernet, wifi, loopback, etc.
	State       string    `json:"state"` // up, down, unknown
	IPAddresses []string  `json:"ip_addresses"`
	MACAddress  string    `json:"mac_address"`
	MTU         int       `json:"mtu"`
	RXBytes     uint64    `json:"rx_bytes"`
	TXBytes     uint64    `json:"tx_bytes"`
	RXPackets   uint64    `json:"rx_packets"`
	TXPackets   uint64    `json:"tx_packets"`
	Speed       string    `json:"speed"`        // for ethernet interfaces
	SSID        string    `json:"ssid"`         // for wifi interfaces
	SignalLevel int       `json:"signal_level"` // for wifi interfaces in dBm
	LastUpdated time.Time `json:"last_updated"`
}

// ConnectionInfo represents network connection details
type ConnectionInfo struct {
	Interface   string `json:"interface"`
	Protocol    string `json:"protocol"` // tcp, udp
	LocalAddr   string `json:"local_addr"`
	RemoteAddr  string `json:"remote_addr"`
	State       string `json:"state"`
	ProcessName string `json:"process_name"`
	PID         int    `json:"pid"`
}

// WiFiNetwork represents an available WiFi network
type WiFiNetwork struct {
	SSID        string    `json:"ssid"`
	BSSID       string    `json:"bssid"`
	Security    string    `json:"security"`     // WPA2, WPA3, Open, etc.
	SignalLevel int       `json:"signal_level"` // Signal strength in dBm
	Frequency   string    `json:"frequency"`    // 2.4GHz, 5GHz
	Connected   bool      `json:"connected"`    // Whether currently connected to this network
	LastSeen    time.Time `json:"last_seen"`
}

// NetworkStats represents overall network statistics
type NetworkStats struct {
	TotalInterfaces  int       `json:"total_interfaces"`
	ActiveInterfaces int       `json:"active_interfaces"`
	TotalRXBytes     uint64    `json:"total_rx_bytes"`
	TotalTXBytes     uint64    `json:"total_tx_bytes"`
	DefaultGateway   string    `json:"default_gateway"`
	DNSServers       []string  `json:"dns_servers"`
	LastUpdated      time.Time `json:"last_updated"`
}

// NewManager creates a new network manager instance
func NewManager() *Manager {
	return &Manager{}
}

// GetInterfaces retrieves all network interfaces with their details, show only user-relevant ones (ethernet and wifi)
func (m *Manager) GetInterfaces() ([]Interface, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get network interfaces: %w", err)
	}

	var result []Interface
	for _, iface := range interfaces {
		netInterface, err := m.getInterfaceDetails(iface)
		if err != nil {
			// Log error but continue with other interfaces
			continue
		}

		// Include ethernet, wifi, and loopback (used in tests and basic diagnostics)
		if netInterface.Type == "ethernet" || netInterface.Type == "wifi" || netInterface.Type == "loopback" {
			result = append(result, netInterface)
		}
	}

	return result, nil
}

// GetPrimaryInterface returns the primary/active network interface being used for connectivity
// Priority: 1) Interface with most traffic, 2) Up with valid (non-link-local) IP, 3) nil if none found
func (m *Manager) GetPrimaryInterface() (*Interface, error) {
	interfaces, err := m.GetInterfaces()
	if err != nil {
		return nil, err
	}

	var primaryInterface *Interface
	var maxTraffic uint64

	for i := range interfaces {
		iface := &interfaces[i]

		// Skip loopback
		if iface.Type == "loopback" || iface.Name == "lo" {
			continue
		}

		// Must be up and have IP addresses
		if iface.State != "up" || len(iface.IPAddresses) == 0 {
			continue
		}

		// Check if interface has valid (non-link-local) IP addresses
		hasValidIP := false
		for _, addr := range iface.IPAddresses {
			// Skip link-local IPv4 (169.254.x.x) and IPv6 link-local (fe80::)
			if !strings.HasPrefix(addr, "169.254.") && !strings.HasPrefix(addr, "fe80:") {
				hasValidIP = true
				break
			}
		}
		if !hasValidIP {
			continue
		}

		// Pick interface with most traffic (most likely the active one)
		totalTraffic := iface.RXBytes + iface.TXBytes
		if totalTraffic > maxTraffic || primaryInterface == nil {
			maxTraffic = totalTraffic
			primaryInterface = iface
		}
	}

	if primaryInterface == nil {
		return nil, fmt.Errorf("no active network interface found")
	}

	return primaryInterface, nil
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// getInterfaceDetails gets detailed information for a specific interface
func (m *Manager) getInterfaceDetails(iface net.Interface) (Interface, error) {
	netIface := Interface{
		Name:        iface.Name,
		MACAddress:  iface.HardwareAddr.String(),
		MTU:         iface.MTU,
		LastUpdated: time.Now(),
	}

	// Get interface state
	if iface.Flags&net.FlagUp != 0 {
		netIface.State = "up"
	} else {
		netIface.State = "down"
	}

	// Determine interface type
	netIface.Type = m.determineInterfaceType(iface.Name)

	// Get IP addresses
	addrs, err := iface.Addrs()
	if err == nil {
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				netIface.IPAddresses = append(netIface.IPAddresses, ipnet.IP.String())
			}
		}
	}

	// Get traffic statistics
	m.getInterfaceStats(&netIface)

	// Get additional details for specific interface types
	switch netIface.Type {
	case "wifi":
		m.getWifiDetails(&netIface)
	case "ethernet":
		m.getEthernetDetails(&netIface)
	}

	return netIface, nil
}

// determineInterfaceType determines the type of network interface
func (m *Manager) determineInterfaceType(name string) string {
	// Common interface naming patterns
	switch {
	case name == "lo":
		return "loopback"
	case strings.HasPrefix(name, "wl"), strings.HasPrefix(name, "wlan"):
		return "wifi"
	case strings.HasPrefix(name, "en"), strings.HasPrefix(name, "eth"):
		return "ethernet"
	case strings.HasPrefix(name, "docker"), strings.HasPrefix(name, "br-"):
		return "bridge"
	case strings.HasPrefix(name, "veth"):
		return "virtual"
	default:
		return "unknown"
	}
}

// getInterfaceStats gets traffic statistics for an interface from /proc/net/dev
func (m *Manager) getInterfaceStats(iface *Interface) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, iface.Name+":") {
			fields := strings.Fields(line)
			if len(fields) >= 17 {
				// Parse receive stats (bytes, packets)
				if rxBytes, err := strconv.ParseUint(fields[1], 10, 64); err == nil {
					iface.RXBytes = rxBytes
				}
				if rxPackets, err := strconv.ParseUint(fields[2], 10, 64); err == nil {
					iface.RXPackets = rxPackets
				}
				// Parse transmit stats (bytes, packets)
				if txBytes, err := strconv.ParseUint(fields[9], 10, 64); err == nil {
					iface.TXBytes = txBytes
				}
				if txPackets, err := strconv.ParseUint(fields[10], 10, 64); err == nil {
					iface.TXPackets = txPackets
				}
			}
			break
		}
	}
}

// getWifiDetails gets additional details for wifi interfaces
func (m *Manager) getWifiDetails(iface *Interface) {
	// Try to get wifi info using iwconfig (if available)
	cmd := exec.Command("iwconfig", iface.Name)
	output, err := cmd.Output()
	if err != nil {
		return
	}

	outputStr := string(output)

	// Extract SSID
	if ssidMatch := regexp.MustCompile(`ESSID:"([^"]*)"`).FindStringSubmatch(outputStr); len(ssidMatch) > 1 {
		iface.SSID = ssidMatch[1]
	}

	// Extract signal level
	if signalMatch := regexp.MustCompile(`Signal level=(-?\d+) dBm`).FindStringSubmatch(outputStr); len(signalMatch) > 1 {
		if level, err := strconv.Atoi(signalMatch[1]); err == nil {
			iface.SignalLevel = level
		}
	}
}

// getEthernetDetails gets additional details for ethernet interfaces
func (m *Manager) getEthernetDetails(iface *Interface) {
	// Try to get link speed using ethtool (if available)
	cmd := exec.Command("ethtool", iface.Name)
	output, err := cmd.Output()
	if err != nil {
		return
	}

	outputStr := string(output)

	// Extract speed
	if speedMatch := regexp.MustCompile(`Speed: (\d+Mb/s)`).FindStringSubmatch(outputStr); len(speedMatch) > 1 {
		iface.Speed = speedMatch[1]
	}
}

// ------------

// SetInterfaceState enables or disables a network interface
func (m *Manager) SetInterfaceState(interfaceName string, up bool) error {
	var action string
	if up {
		action = "up"
	} else {
		action = "down"
	}

	cmd := exec.Command("ip", "link", "set", interfaceName, action)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set interface %s %s: %w", interfaceName, action, err)
	}

	return nil
}

// GetConnections retrieves active network connections
func (m *Manager) GetConnections() ([]ConnectionInfo, error) {
	var connections []ConnectionInfo

	// Get TCP connections
	tcpConns, err := m.getConnectionsFromFile("/proc/net/tcp", "tcp")
	if err == nil {
		connections = append(connections, tcpConns...)
	}

	// Get UDP connections
	udpConns, err := m.getConnectionsFromFile("/proc/net/udp", "udp")
	if err == nil {
		connections = append(connections, udpConns...)
	}

	return connections, nil
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// getConnectionsFromFile parses connections from /proc/net/tcp or /proc/net/udp
func (m *Manager) getConnectionsFromFile(filename, protocol string) ([]ConnectionInfo, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var connections []ConnectionInfo
	scanner := bufio.NewScanner(file)

	// Skip header line
	if scanner.Scan() {
		// Process data lines
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			fields := strings.Fields(line)

			if len(fields) >= 4 {
				conn := ConnectionInfo{
					Protocol: protocol,
				}

				// Parse local and remote addresses
				if localAddr := m.parseAddress(fields[1]); localAddr != "" {
					conn.LocalAddr = localAddr
				}
				if remoteAddr := m.parseAddress(fields[2]); remoteAddr != "" {
					conn.RemoteAddr = remoteAddr
				}

				// Parse connection state for TCP
				if protocol == "tcp" && len(fields) >= 4 {
					conn.State = m.parseTCPState(fields[3])
				}

				connections = append(connections, conn)
			}
		}
	}

	return connections, nil
}

// parseAddress converts hex address format to readable format
func (m *Manager) parseAddress(hexAddr string) string {
	parts := strings.Split(hexAddr, ":")
	if len(parts) != 2 {
		return ""
	}

	// Parse IP (little endian hex)
	ipHex := parts[0]
	if len(ipHex) != 8 {
		return ""
	}

	ip := fmt.Sprintf("%d.%d.%d.%d",
		parseInt(ipHex[6:8]),
		parseInt(ipHex[4:6]),
		parseInt(ipHex[2:4]),
		parseInt(ipHex[0:2]),
	)

	// Parse port
	portHex := parts[1]
	port := parseInt(portHex)

	return fmt.Sprintf("%s:%d", ip, port)
}

// parseInt parses hex string to int
func parseInt(hex string) int {
	if val, err := strconv.ParseInt(hex, 16, 32); err == nil {
		return int(val)
	}
	return 0
}

// parseTCPState converts TCP state number to string
func (m *Manager) parseTCPState(stateHex string) string {
	state := parseInt(stateHex)

	states := map[int]string{
		1:  "ESTABLISHED",
		2:  "SYN_SENT",
		3:  "SYN_RECV",
		4:  "FIN_WAIT1",
		5:  "FIN_WAIT2",
		6:  "TIME_WAIT",
		7:  "CLOSE",
		8:  "CLOSE_WAIT",
		9:  "LAST_ACK",
		10: "LISTEN",
		11: "CLOSING",
	}

	if stateName, exists := states[state]; exists {
		return stateName
	}
	return "UNKNOWN"
}

// ------------

// GetNetworkStats retrieves overall network statistics
func (m *Manager) GetNetworkStats() (NetworkStats, error) {
	stats := NetworkStats{
		LastUpdated: time.Now(),
	}

	// Get filtered interfaces (only ethernet and wifi) to calculate stats
	interfaces, err := m.GetInterfaces()
	if err != nil {
		return stats, err
	}

	stats.TotalInterfaces = len(interfaces)
	for _, iface := range interfaces {
		if iface.State == "up" {
			stats.ActiveInterfaces++
		}
		stats.TotalRXBytes += iface.RXBytes
		stats.TotalTXBytes += iface.TXBytes
	}

	// Get default gateway
	stats.DefaultGateway = m.getDefaultGateway()

	// Get DNS servers
	stats.DNSServers = m.getDNSServers()

	return stats, nil
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// getDefaultGateway gets the default gateway from routing table
func (m *Manager) getDefaultGateway() string {
	cmd := exec.Command("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	// Parse output to find gateway
	lines := strings.SplitSeq(string(output), "\n")
	for line := range lines {
		if strings.Contains(line, "default via") {
			fields := strings.Fields(line)
			for i, field := range fields {
				if field == "via" && i+1 < len(fields) {
					return fields[i+1]
				}
			}
		}
	}

	return ""
}

// getDNSServers gets DNS servers from /etc/resolv.conf
func (m *Manager) getDNSServers() []string {
	var servers []string

	file, err := os.Open("/etc/resolv.conf")
	if err != nil {
		return servers
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "nameserver") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				servers = append(servers, fields[1])
			}
		}
	}

	return servers
}

// ------------

// ScanWiFiNetworks scans for available WiFi networks
func (m *Manager) ScanWiFiNetworks() ([]WiFiNetwork, error) {
	wifiInterface, err := m.getWiFiInterface()
	if err != nil {
		return nil, fmt.Errorf("no WiFi interface found: %w", err)
	}

	// Use nmcli (NetworkManager)
	if m.commandExists("nmcli") {
		if networks, err := m.scanWithNmcli(wifiInterface); err == nil && len(networks) > 0 {
			return networks, nil
		}
	}

	return nil, errors.New(`failed to scan WiFi networks: nmcli not found or no networks found ¯\(°_o)/¯`)
}

// --- Helper functions ⊹╰(⌣ʟ⌣)╯⊹ ---

// commandExists checks if a command exists in PATH
func (m *Manager) commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// scanWithNmcli uses nmcli device wifi list to get networks
func (m *Manager) scanWithNmcli(wifiInterface string) ([]WiFiNetwork, error) {
	cmd := exec.Command("nmcli", "-f", "SSID,BSSID,SECURITY,SIGNAL,FREQ,IN-USE", "device", "wifi", "list", "ifname", wifiInterface)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	networks := m.parseNmcliWifiList(string(output))
	// Mark connected from current SSID if nmcli didn't show IN-USE properly
	current := m.getCurrentConnectedSSID()
	if current != "" {
		for i := range networks {
			if networks[i].SSID == current {
				networks[i].Connected = true
			}
		}
	}
	return networks, nil
}

// parseNmcliWifiList parses nmcli wifi list output
// Expected columns (after selecting fields): SSID  BSSID  SECURITY  SIGNAL  FREQ  IN-USE
func (m *Manager) parseNmcliWifiList(out string) []WiFiNetwork {
	lines := strings.Split(out, "\n")
	var networks []WiFiNetwork
	if len(lines) == 0 {
		return networks
	}
	// Determine column start positions from header to more robustly slice fields with spaces in SSID
	header := lines[0]
	colIdx := func(name string) int { return strings.Index(header, name) }
	// Fallback simple field-based parsing if header missing expected columns
	useSimple := colIdx("SSID") == -1 || colIdx("BSSID") == -1

	for i := 1; i < len(lines); i++ { // skip header
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		if useSimple {
			fields := strings.Fields(line)
			if len(fields) < 6 {
				continue
			}
			ssid := fields[0]
			bssid := fields[1]
			security := fields[2]
			signalStr := fields[3]
			freq := fields[4]
			inUse := fields[5]
			level, _ := strconv.Atoi(signalStr)
			networks = append(networks, buildNmcliNetwork(ssid, bssid, security, freq, inUse, level))
			continue
		}
		// Column slicing approach
		ssid := strings.TrimSpace(sliceByIdx(line, colIdx("SSID"), colIdx("BSSID")))
		bssid := strings.TrimSpace(sliceByIdx(line, colIdx("BSSID"), colIdx("SECURITY")))
		security := strings.TrimSpace(sliceByIdx(line, colIdx("SECURITY"), colIdx("SIGNAL")))
		signalStr := strings.TrimSpace(sliceByIdx(line, colIdx("SIGNAL"), colIdx("FREQ")))
		freq := strings.TrimSpace(sliceByIdx(line, colIdx("FREQ"), colIdx("IN-USE")))
		inUse := strings.TrimSpace(sliceByIdx(line, colIdx("IN-USE"), len(line)))
		if ssid == "" && bssid == "" {
			continue
		}
		level, _ := strconv.Atoi(signalStr)
		networks = append(networks, buildNmcliNetwork(ssid, bssid, security, freq, inUse, level))
	}
	return networks
}

func sliceByIdx(line string, start, end int) string {
	if start < 0 || start >= len(line) {
		return ""
	}
	if end < 0 || end > len(line) {
		end = len(line)
	}
	if end < start {
		end = len(line)
	}
	return line[start:end]
}

func buildNmcliNetwork(ssid, bssid, security, freq, inUse string, level int) WiFiNetwork {
	freqFriendly := freq
	if strings.HasPrefix(freq, "2.4") {
		freqFriendly = "2.4GHz"
	}
	if strings.HasPrefix(freq, "5") {
		freqFriendly = "5GHz"
	}
	return WiFiNetwork{
		SSID:        ssid,
		BSSID:       bssid,
		Security:    normalizeSecurity(security),
		SignalLevel: -1 * (100 - level),
		Frequency:   freqFriendly,
		Connected:   strings.Contains(inUse, "*") || strings.Contains(strings.ToLower(inUse), "yes"),
		LastSeen:    time.Now(),
	}
}

// normalizeSecurity maps nmcli security field to simplified labels
func normalizeSecurity(sec string) string {
	if sec == "--" || sec == "" {
		return "Open"
	}
	if strings.Contains(sec, "WPA3") {
		return "WPA3"
	}
	if strings.Contains(sec, "WPA2") {
		return "WPA2"
	}
	if strings.Contains(sec, "WPA") {
		return "WPA"
	}
	return sec
}

// getWiFiInterface finds the first available WiFi interface
func (m *Manager) getWiFiInterface() (string, error) {
	interfaces, err := m.GetInterfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		if iface.Type == "wifi" {
			return iface.Name, nil
		}
	}

	return "", fmt.Errorf("no WiFi interface found")
}

// getCurrentConnectedSSID gets the currently connected WiFi SSID
func (m *Manager) getCurrentConnectedSSID() string {
	wifiInterface, err := m.getWiFiInterface()
	if err != nil {
		return ""
	}

	cmd := exec.Command("iwconfig", wifiInterface)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	if ssidMatch := regexp.MustCompile(`ESSID:"([^"]*)"`).FindStringSubmatch(string(output)); len(ssidMatch) > 1 {
		return ssidMatch[1]
	}

	return ""
}

// ConnectToWiFi connects to a WiFi network with the given SSID and password
func (m *Manager) ConnectToWiFi(ssid, password string) error {
	wifiInterface, err := m.getWiFiInterface()
	if err != nil {
		return fmt.Errorf("no WiFi interface found: %w", err)
	}

	// Prefer NetworkManager if present (desktop environments)
	if m.commandExists("nmcli") {
		if err := m.connectViaNmcli(wifiInterface, ssid, password); err == nil {
			return nil
		} else {
			// Attempt fallback wpa_supplicant only if password provided (secured network)
			// Continue to fallback path below
		}
	}

	// For direct wpa_supplicant usage we usually need root
	if os.Geteuid() != 0 {
		return fmt.Errorf("wpa_supplicant fallback requires root privileges (run glimmy with sudo)")
	}

	// Bring interface up just in case
	_ = exec.Command("ip", "link", "set", wifiInterface, "up").Run()

	// If an old wpa_supplicant instance is bound to the interface, kill it (best effort)
	_ = exec.Command("pkill", "-f", fmt.Sprintf("wpa_supplicant.*%s", wifiInterface)).Run()
	time.Sleep(300 * time.Millisecond)

	// Build config (use wpa_passphrase if available for proper hashing)
	var configContent string
	if m.commandExists("wpa_passphrase") {
		out, err := exec.Command("wpa_passphrase", ssid, password).CombinedOutput()
		if err == nil && len(out) > 0 {
			configContent = "ctrl_interface=/run/wpa_supplicant\nupdate_config=1\n" + string(out)
		}
	}
	if configContent == "" {
		// Fallback minimal config (plain PSK) WPA2/WPA-PSK assumed
		configContent = fmt.Sprintf(`ctrl_interface=/run/wpa_supplicant
update_config=1
network={
    ssid="%s"
    psk="%s"
    key_mgmt=WPA-PSK
}`, escapeQuotes(ssid), escapeQuotes(password))
	}

	tmpFile, err := os.CreateTemp("", "wpa_supplicant_*.conf")
	if err != nil {
		return fmt.Errorf("failed to create temp config file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	_, _ = tmpFile.WriteString(configContent)
	tmpFile.Close()

	// Start wpa_supplicant in background
	wpCmd := exec.Command("wpa_supplicant", "-B", "-i", wifiInterface, "-c", tmpFile.Name())
	if out, err := wpCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start wpa_supplicant: %w: %s", err, strings.TrimSpace(string(out)))
	}

	// Request DHCP lease (blocking, single attempt, verbose for diagnostics)
	if m.commandExists("udhcpc") {
		dhcpCmd := exec.Command("udhcpc", "-i", wifiInterface, "-n", "-q")
		if out, err := dhcpCmd.CombinedOutput(); err != nil {
			// Not fatal—some systems use systemd-networkd already
			// Return enriched error but allow UI to proceed
			return fmt.Errorf("associated but DHCP failed (may still get IP via another manager): %w: %s", err, tailLines(string(out), 6))
		}
	}

	// Wait briefly for IP assignment (poll)
	ok := false
	for range 10 {
		if hasUsableIP(wifiInterface) {
			ok = true
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !ok {
		return fmt.Errorf("connected (layer2) but no IP after timeout (check router or DHCP service)")
	}

	return nil
}

// connectViaNmcli attempts connection using NetworkManager
func (m *Manager) connectViaNmcli(iface, ssid, password string) error {
	// First simple attempt (nmcli will infer security)
	baseArgs := []string{"device", "wifi", "connect", ssid, "ifname", iface}
	if password != "" { // only add password if provided
		baseArgs = append(baseArgs, "password", password)
	}
	if err := exec.Command("nmcli", baseArgs...).Run(); err == nil {
		return nil
	} else {
		// Gather security type from scan
		sec := m.getSecurityForSSID(iface, ssid)
		// Remove any existing connection profile with same name to avoid conflicts
		_ = exec.Command("nmcli", "connection", "delete", "id", ssid).Run()

		// Determine key management
		keyMgmtOptions := []string{}
		if sec == "Open" || password == "" {
			keyMgmtOptions = append(keyMgmtOptions, "none")
		} else {
			// Prioritize WPA3 SAE then WPA2 PSK
			if strings.Contains(sec, "WPA3") {
				keyMgmtOptions = append(keyMgmtOptions, "sae")
			}
			keyMgmtOptions = append(keyMgmtOptions, "wpa-psk")
		}

		var lastErr error
		for _, km := range keyMgmtOptions {
			// Add connection explicitly
			conName := fmt.Sprintf("glimmy-%s-%s", ssid, km)
			// Clean any remnants
			_ = exec.Command("nmcli", "connection", "delete", conName).Run()

			args := []string{"connection", "add", "type", "wifi", "ifname", iface, "con-name", conName, "ssid", ssid}
			if km != "none" {
				args = append(args, "wifi-sec.key-mgmt", km)
				if password != "" {
					args = append(args, "wifi-sec.psk", password)
				}
			}
			if out, err := exec.Command("nmcli", args...).CombinedOutput(); err != nil {
				lastErr = fmt.Errorf("nmcli add (%s) failed: %w: %s", km, err, tailLines(string(out), 4))
				continue
			}
			// Bring connection up
			if out, err := exec.Command("nmcli", "connection", "up", conName).CombinedOutput(); err != nil {
				lastErr = fmt.Errorf("nmcli up (%s) failed: %w: %s", km, err, tailLines(string(out), 4))
				// Remove failed profile
				_ = exec.Command("nmcli", "connection", "delete", conName).Run()
				continue
			}
			// Success: optionally rename to SSID canonical name
			_ = exec.Command("nmcli", "connection", "modify", conName, "connection.id", ssid).Run()
			return nil
		}
		if lastErr != nil {
			return lastErr
		}
		return fmt.Errorf("nmcli connection attempts exhausted for %s", ssid)
	}
}

// getSecurityForSSID scans with nmcli to find security type for given SSID
func (m *Manager) getSecurityForSSID(iface, ssid string) string {
	if !m.commandExists("nmcli") {
		return "Unknown"
	}
	out, err := exec.Command("nmcli", "-f", "SSID,SECURITY", "device", "wifi", "list", "ifname", iface).CombinedOutput()
	if err != nil {
		return "Unknown"
	}
	lines := strings.Split(string(out), "\n")
	for i := 1; i < len(lines); i++ { // skip header
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		// SSID may have spaces; SECURITY aligned right. Simple approach: check prefix match
		if strings.Contains(line, ssid) {
			// Extract security (last field(s))
			fields := strings.Fields(line)
			if len(fields) > 1 {
				sec := fields[len(fields)-1]
				return normalizeSecurity(sec)
			}
		}
	}
	return "Unknown"
}

// escapeQuotes ensures embedded quotes in SSID/password do not break config
func escapeQuotes(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

// hasUsableIP checks if interface has a non-loopback, non-link-local IPv4 address
func hasUsableIP(ifaceName string) bool {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return false
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok {
			ip := ipnet.IP
			if ip.To4() != nil && !ip.IsLoopback() && !ip.IsUnspecified() {
				return true
			}
		}
	}
	return false
}

// tailLines returns the last n lines of a multiline string
func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

// ------------
