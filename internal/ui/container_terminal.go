// Package ui/container_terminal provides the ContainerTerminalModel for interactive container terminals
// This model allows nerds to interact in a nerdy way with their containers -> (⌐⊙_⊙)
package ui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/creack/pty"

	"github.com/zephyrdassouli/glimmy/internal/container"
)

// ContainerTerminalModel represents an interactive terminal for a container
type ContainerTerminalModel struct {
	container        container.Container
	containerManager *container.Manager
	styles           *Styles
	ptmx             *os.File
	ptyCmd           *exec.Cmd
	ptyCols          int
	ptyRows          int
	termLines        []string
	partialLine      string
	cursorCol        int
	maxOutputLines   int
	loading          bool
	loadingAnimation *AnimationComponent
	width            int
	height           int
}

// NewContainerTerminalModel creates a new container terminal model
func NewContainerTerminalModel(cont container.Container) *ContainerTerminalModel {
	return &ContainerTerminalModel{
		container:        cont,
		containerManager: container.NewManager(),
		styles:           NewStyles(),
		termLines:        []string{},
		maxOutputLines:   20,
		loading:          false,
		loadingAnimation: NewAnimation(BouncingBallFrames(), 10),
		width:            0,
		height:           0,
	}
}

// NewContainerTerminalEmbedded creates an embedded terminal instance (no navigation on Esc/exit)
func NewContainerTerminalEmbedded(cont container.Container) *ContainerTerminalModel {
	m := NewContainerTerminalModel(cont)
	return m
}

// SetSize sets preferred rendering size (used in embedded mode)
func (m *ContainerTerminalModel) SetSize(width, height int) {
	if width > 0 {
		m.width = width
	}
	if height > 0 {
		m.height = height
	}
	// Adjust maxOutputLines to height minus borders/padding and prompt line
	inner := height - 5
	if inner < 5 {
		inner = 5
	}
	m.maxOutputLines = inner
	// Resize PTY to new dimensions
	m.resizePTY()
}

func NewContainerTerminalModelWithInit(cont container.Container) (*ContainerTerminalModel, tea.Cmd) {
	m := NewContainerTerminalModel(cont)
	return m, m.Init()
}

// Init implements tea.Model
func (m *ContainerTerminalModel) Init() tea.Cmd {
	// Add welcome message
	appName := m.formatAppName(m.container.Name)
	m.termLines = append(m.termLines,
		m.styles.Muted.Render(fmt.Sprintf("(ʘ‿ʘ)╯ Connected to %s container", appName)),
		m.styles.Muted.Render("Interactive shell started. Use 'exit' leave"),
		"\n",
	)
	return tea.Batch(
		m.loadingAnimation.Start(),
		m.startPTY(),
	)
}

// Update implements tea.Model
func (m *ContainerTerminalModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update size and resize PTY
		m.width = msg.Width
		m.height = msg.Height
		m.resizePTY()
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte{0x03}) // Ctrl+C
			}
			return m, nil
		case tea.KeyEsc:
			return m, func() tea.Msg { return terminalExitMsg{} }
		case tea.KeyEnter:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\r"))
			}
		case tea.KeyBackspace:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte{0x7f})
			}
		case tea.KeyDelete:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\x1b[3~"))
			}
		case tea.KeyTab:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\t"))
			}
		case tea.KeySpace:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte(" "))
			}
		case tea.KeyLeft:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\x1b[D"))
			}
		case tea.KeyRight:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\x1b[C"))
			}
		case tea.KeyUp:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\x1b[A"))
			}
		case tea.KeyDown:
			if m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte("\x1b[B"))
			}
		default:
			if msg.Type == tea.KeyRunes && m.ptmx != nil {
				_, _ = m.ptmx.Write([]byte(string(msg.Runes)))
			}
		}

	case ptyStartedMsg:
		if msg.err != nil {
			m.termLines = append(m.termLines, fmt.Sprintf("Failed to start shell: %v  (⩾﹏⩽)", msg.err))
			return m, nil
		}
		m.ptmx = msg.ptmx
		m.ptyCmd = msg.cmd
		// Set initial size
		m.resizePTY()
		// Begin reading
		return m, m.readPTYChunk()
	case ptyDataMsg:
		m.appendPTYData(msg.data)
		return m, m.readPTYChunk()
	case ptyClosedMsg:
		m.termLines = append(m.termLines, "Bye ! (⌐⊙_⊙)")
		if m.ptmx != nil {
			_ = m.ptmx.Close()
		}
		m.ptmx = nil
		m.ptyCmd = nil
		// Notify parent to exit the terminal view
		return m, func() tea.Msg { return terminalExitMsg{} }
	}

	// Handle loading animation updates
	if animCmd := m.loadingAnimation.Update(msg); animCmd != nil {
		return m, animCmd
	}
	return m, nil
}

// View implements tea.Model
func (m *ContainerTerminalModel) View() string {
	var s strings.Builder

	// Decide dimensions
	width := 80
	height := 22

	if m.width > 0 {
		width = m.width
	}
	if m.height > 0 {
		height = m.height
	}

	// Terminal output area - ensure consistent height
	terminalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.styles.Info.GetForeground()).
		Padding(0, 1).
		Width(width).
		Height(height)

	var terminalContent strings.Builder

	// Compute content size
	contentWidth := width - 4
	if contentWidth < 1 {
		contentWidth = 1
	}
	contentHeight := height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}

	// Wrap past lines and current line separately
	wrappedPast := m.wrapLines(m.termLines, contentWidth)
	currentWrapped := m.wrapLines([]string{m.partialLine}, contentWidth)
	// Determine cursor segment and column within segment
	curSegIdx := 0
	curSegCol := m.cursorCol
	if contentWidth > 0 {
		curSegIdx = m.cursorCol / contentWidth
		curSegCol = m.cursorCol % contentWidth
	}
	totalWrapped := append(wrappedPast, currentWrapped...)
	// Establish visible window
	start := 0
	if len(totalWrapped) > contentHeight {
		start = len(totalWrapped) - contentHeight
		totalWrapped = totalWrapped[start:]
	}
	// Overlay cursor if within visible range
	cursorGlobal := len(wrappedPast) + curSegIdx
	cursorLocal := cursorGlobal - start
	if cursorLocal >= 0 && cursorLocal < len(totalWrapped) {
		totalWrapped[cursorLocal] = m.overlayCursor(totalWrapped[cursorLocal], curSegCol, contentWidth)
	}
	// Render exactly contentHeight lines, padding with blanks if needed
	for i := 0; i < contentHeight; i++ {
		if i < len(totalWrapped) {
			terminalContent.WriteString(totalWrapped[i])
		}
		terminalContent.WriteString("\n")
	}

	s.WriteString(terminalStyle.Render(terminalContent.String()))

	return s.String()
}

// startPTY starts an interactive shell inside the container via nerdctl and PTY
func (m *ContainerTerminalModel) startPTY() tea.Cmd {
	return func() tea.Msg {
		// Start interactive shell inside the container
		cmd := exec.Command("nerdctl", "exec", "-it", m.container.Name, "sh")
		ptmx, err := pty.Start(cmd)
		if err != nil {
			return ptyStartedMsg{err: err}
		}
		return ptyStartedMsg{ptmx: ptmx, cmd: cmd, err: nil}
	}
}

// readPTYChunk reads one chunk from PTY
func (m *ContainerTerminalModel) readPTYChunk() tea.Cmd {
	if m.ptmx == nil {
		return nil
	}
	return func() tea.Msg {
		buf := make([]byte, 4096)
		n, err := m.ptmx.Read(buf)
		if n > 0 {
			return ptyDataMsg{data: string(buf[:n])}
		}
		if err != nil {
			if err == io.EOF {
				return ptyClosedMsg{err: nil}
			}
			return ptyClosedMsg{err: err}
		}
		// No data, try again
		return ptyDataMsg{data: ""}
	}
}

// appendPTYData appends raw PTY data, maintaining line boundaries
func (m *ContainerTerminalModel) appendPTYData(data string) {
	if data == "" {
		return
	}
	// Process byte-by-byte, handle CSI
	b := []byte(data)
	i := 0
	inCSI := false
	var csi []byte
	for i < len(b) {
		ch := b[i]
		if inCSI {
			csi = append(csi, ch)
			// End when we hit a final byte (ASCII letter or '@')
			if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '@' {
				// Interpret a few commands
				cmd := ch
				// parse last integer parameter (default 1)
				n := 1
				// scan backwards for digits before the final byte
				j := len(csi) - 2
				mul := 1
				val := 0
				found := false
				for ; j >= 0; j-- {
					if csi[j] >= '0' && csi[j] <= '9' {
						val = int(csi[j]-'0')*mul + val
						mul *= 10
						found = true
					} else if csi[j] == ';' || csi[j] == '[' {
						break
					}
				}
				if found && val > 0 {
					n = val
				}
				switch cmd {
				case 'C': // cursor forward
					r := []rune(m.partialLine)
					m.cursorCol += n
					if m.cursorCol > len(r) {
						m.cursorCol = len(r)
					}
				case 'D': // cursor backward
					m.cursorCol -= n
					if m.cursorCol < 0 {
						m.cursorCol = 0
					}
				case 'G': // move to column n (1-based)
					r := []rune(m.partialLine)
					if n < 1 {
						n = 1
					}
					m.cursorCol = n - 1
					if m.cursorCol > len(r) {
						m.cursorCol = len(r)
					}
				}
				inCSI = false
				csi = csi[:0]
				i++
				continue
			}
			i++
			continue
		}
		switch ch {
		case 0x1b:
			if i+1 < len(b) && b[i+1] == '[' {
				inCSI = true
				csi = csi[:0]
				csi = append(csi, '[')
				i += 2
				continue
			}
		case '\r': // carriage return
			if i+1 < len(b) && b[i+1] == '\n' {
				m.termLines = append(m.termLines, m.partialLine)
				m.partialLine = ""
				m.cursorCol = 0
				i += 2
				continue
			}
			// Clear current line so the shell can redraw from the start
			m.partialLine = ""
			m.cursorCol = 0
		case '\n':
			m.termLines = append(m.termLines, m.partialLine)
			m.partialLine = ""
			m.cursorCol = 0
		case 0x08, 0x7f: // backspace/delete
			if m.cursorCol > 0 {
				r := []rune(m.partialLine)
				if m.cursorCol > len(r) {
					m.cursorCol = len(r)
				}
				r = append(r[:m.cursorCol-1], r[m.cursorCol:]...)
				m.partialLine = string(r)
				m.cursorCol--
			}
		default:
			r := []rune(m.partialLine)
			if m.cursorCol > len(r) {
				m.cursorCol = len(r)
			}
			r = append(r[:m.cursorCol], append([]rune{rune(ch)}, r[m.cursorCol:]...)...)
			m.partialLine = string(r)
			m.cursorCol++
		}
		i++
	}
	// Cap buffer to a reasonable size
	if len(m.termLines) > 2000 {
		m.termLines = m.termLines[len(m.termLines)-2000:]
	}
}

// wrapLines wraps each line to the given width
func (m *ContainerTerminalModel) wrapLines(lines []string, width int) []string {
	if width <= 0 {
		return lines
	}
	var out []string
	for _, line := range lines {
		r := []rune(line)
		for len(r) > width {
			out = append(out, string(r[:width]))
			r = r[width:]
		}
		out = append(out, string(r))
	}
	return out
}

// overlayCursor overlays a block cursor at the given column in a line
func (m *ContainerTerminalModel) overlayCursor(line string, col int, width int) string {
	if width <= 0 {
		return line
	}
	r := []rune(line)
	if col < 0 {
		col = 0
	}
	if col >= width {
		col = width - 1
		if col < 0 {
			col = 0
		}
	}
	cursor := '│'
	if col >= len(r) {
		pad := make([]rune, col-len(r))
		for i := range pad {
			pad[i] = ' '
		}
		r = append(r, pad...)
		r = append(r, cursor)
	} else {
		rr := make([]rune, 0, len(r)+1)
		rr = append(rr, r[:col]...)
		rr = append(rr, cursor)
		rr = append(rr, r[col:]...)
		r = rr
	}
	// Truncate to content width to avoid overflow
	if len(r) > width {
		r = r[:width]
	}
	return string(r)
}

// resizePTY resizes the PTY to match the content area
func (m *ContainerTerminalModel) resizePTY() {
	if m.ptmx == nil {
		return
	}
	// Compute content size (accounting for border+padding)
	cols := m.width - 4
	rows := m.height - 2
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	if cols == m.ptyCols && rows == m.ptyRows {
		return
	}
	_ = pty.Setsize(m.ptmx, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	m.ptyCols, m.ptyRows = cols, rows
}

// formatAppName extracts and formats the app name from container name
func (m *ContainerTerminalModel) formatAppName(containerName string) string {
	// Remove glimmy- prefix
	appName := strings.TrimPrefix(containerName, "glimmy-")

	// Replace hyphens with spaces for display, no capitalization
	parts := strings.Split(appName, "-")
	return strings.Join(parts, " ")
}
