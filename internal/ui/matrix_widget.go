// Package ui/matrix_widget provides a cool ass Matrix rain animation
package ui

import (
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Character sets inspired by gomatrix
var halfWidthKana = []rune{
	'｡', '｢', '｣', '､', '･', 'ｦ', 'ｧ', 'ｨ', 'ｩ', 'ｪ', 'ｫ', 'ｬ', 'ｭ', 'ｮ', 'ｯ',
	'ｰ', 'ｱ', 'ｲ', 'ｳ', 'ｴ', 'ｵ', 'ｶ', 'ｷ', 'ｸ', 'ｹ', 'ｺ', 'ｻ', 'ｼ', 'ｽ', 'ｾ', 'ｿ',
	'ﾀ', 'ﾁ', 'ﾂ', 'ﾃ', 'ﾄ', 'ﾅ', 'ﾆ', 'ﾇ', 'ﾈ', 'ﾉ', 'ﾊ', 'ﾋ', 'ﾌ', 'ﾍ', 'ﾎ', 'ﾏ',
	'ﾐ', 'ﾑ', 'ﾒ', 'ﾓ', 'ﾔ', 'ﾕ', 'ﾖ', 'ﾗ', 'ﾘ', 'ﾙ', 'ﾚ', 'ﾛ', 'ﾜ', 'ﾝ',
}

var alphaNumerics = []rune{
	'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O',
	'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
	'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o',
	'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
}

// Mix of all characters for authentic Matrix feel
var allMatrixChars = append(halfWidthKana, alphaNumerics...)

// Stream represents a falling column of characters
type Stream struct {
	column int
	row    int
	length int
	speed  int
	chars  []rune
	active bool
}

type MatrixWidget struct {
	width   int
	height  int
	streams []*Stream
	frame   int
	grid    [][]rune
	ageGrid [][]int
}

func (m MatrixWidget) Init() tea.Cmd {
	return m.tick()
}

func (m MatrixWidget) tick() tea.Cmd {
	return tea.Tick(time.Millisecond*40, func(t time.Time) tea.Msg {
		return matrixFrameMsg{}
	})
}

func NewMatrixWidget(width, height int) MatrixWidget {
	if width <= 0 {
		width = 40
	}
	if height <= 0 {
		height = 20
	}

	// Initialize grid
	grid := make([][]rune, height)
	ageGrid := make([][]int, height)
	for i := range grid {
		grid[i] = make([]rune, width)
		ageGrid[i] = make([]int, width)
		for j := range grid[i] {
			grid[i][j] = ' '
			ageGrid[i][j] = 100 // Start with aged-out characters
		}
	}

	// Create initial streams
	streams := make([]*Stream, 0)
	numInitialStreams := width / 6 // Start with fewer streams

	for range numInitialStreams {
		stream := &Stream{
			column: rand.Intn(width),
			row:    -rand.Intn(height), // Start above screen
			length: rand.Intn(height/2) + 5,
			speed:  1, // constant speed to prevent wiggle
			active: true,
		}
		stream.chars = make([]rune, stream.length)

		// Initialize stream with random characters
		for j := range stream.chars {
			stream.chars[j] = allMatrixChars[rand.Intn(len(allMatrixChars))]
		}

		streams = append(streams, stream)
	}

	return MatrixWidget{
		width:   width,
		height:  height,
		streams: streams,
		grid:    grid,
		ageGrid: ageGrid,
	}
}

func (m MatrixWidget) Update(msg tea.Msg) (MatrixWidget, tea.Cmd) {
	switch msg.(type) {
	case matrixFrameMsg:
		m.frame++
		m.updateMatrix()
		return m, m.tick()
	case tea.WindowSizeMsg:
		// Handle window resize
		return m, nil
	}
	return m, nil
}

func (m *MatrixWidget) updateMatrix() {
	// Age all characters in the grid
	for i := range m.ageGrid {
		for j := range m.ageGrid[i] {
			m.ageGrid[i][j]++
		}
	}

	// Update streams
	for i := len(m.streams) - 1; i >= 0; i-- {
		stream := m.streams[i]
		if !stream.active {
			continue
		}

		// Move stream down
		if m.frame%stream.speed == 0 {
			stream.row++

			// Remove old tail
			tailRow := stream.row - stream.length
			if tailRow >= 0 && tailRow < m.height && stream.column < m.width {
				m.grid[tailRow][stream.column] = ' '
				m.ageGrid[tailRow][stream.column] = 100
			}

			// Add new head and update existing characters
			for j := 0; j < stream.length; j++ {
				charRow := stream.row - j
				if charRow >= 0 && charRow < m.height && stream.column < m.width {
					// Occasionally change characters for that flickering effect
					if rand.Float32() < 0.1 {
						stream.chars[j] = allMatrixChars[rand.Intn(len(allMatrixChars))]
					}

					m.grid[charRow][stream.column] = stream.chars[j]
					m.ageGrid[charRow][stream.column] = j // Age based on position in stream
				}
			}

			// Remove stream if it's completely off screen
			if stream.row-stream.length > m.height {
				stream.active = false
				// Remove from streams slice
				m.streams = append(m.streams[:i], m.streams[i+1:]...)
			}
		}
	}

	// Randomly spawn new streams, avoid columns with recent stream near the top
	if rand.Float32() < 0.40 {
		col := rand.Intn(m.width)
		occupied := false
		for _, s := range m.streams {
			if s.column == col && s.row < 8 {
				occupied = true
				break
			}
		}
		if !occupied {
			ns := &Stream{
				column: col,
				row:    -rand.Intn(5),
				length: rand.Intn(m.height/3) + 8,
				speed:  1,
				active: true,
			}
			ns.chars = make([]rune, ns.length)
			for j := range ns.chars {
				ns.chars[j] = allMatrixChars[rand.Intn(len(allMatrixChars))]
			}
			m.streams = append(m.streams, ns)
		}
	}
}

func (m MatrixWidget) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}

	var lines []string

	for row := 0; row < m.height; row++ {
		var line strings.Builder

		for col := 0; col < m.width; col++ {
			char := m.grid[row][col]
			age := m.ageGrid[row][col]

			// Create color gradient based on age (like gomatrix ^^)
			var style lipgloss.Style
			if age == 0 {
				style = lipgloss.NewStyle().Foreground(Colors.Foreground).Bold(true)
			} else if age < 2 {
				style = lipgloss.NewStyle().Foreground(Colors.Primary)
			} else if age < 5 {
				style = lipgloss.NewStyle().Foreground(Colors.Info)
			} else if age < 8 {
				style = lipgloss.NewStyle().Foreground(Colors.Secondary)
			} else if age < 12 {
				style = lipgloss.NewStyle().Foreground(Colors.Muted)
			} else if age < 15 {
				style = lipgloss.NewStyle().Foreground(Colors.DarkMuted)
			} else {
				style = lipgloss.NewStyle().Foreground(Colors.Background)
			}

			if char == ' ' || age > 20 {
				line.WriteString(" ")
			} else {
				line.WriteString(style.Render(string(char)))
			}
		}

		lines = append(lines, line.String())
	}

	return strings.Join(lines, "\n")
}

func (m MatrixWidget) Resize(width, height int) MatrixWidget {
	if width <= 0 || height <= 0 {
		return m
	}

	// Create new matrix with new dimensions
	return NewMatrixWidget(width, height)
}
