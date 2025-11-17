// Package ui/system_info_animation provides animated system info fields with randomly chosen movement patterns
package ui

import (
	"math"
	"math/rand"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Position represents a 2D position
type Position struct {
	X, Y int
}

// GroupAnimationPattern represents coordinated animations for all 3 fields
type GroupAnimationPattern int

const (
	WaveFormation GroupAnimationPattern = iota
	FollowTheLeader
	Bounce
)

// SystemInfoAnimatedField represents a field that moves around
type SystemInfoAnimatedField struct {
	content   string
	style     lipgloss.Style
	fieldID   int // 0, 1, or 2 for hostname, kernel, uptime
	baseX     int
	baseY     int
	animation *AnimationComponent
}

// NewSystemInfoAnimatedField creates a new animated field
func NewSystemInfoAnimatedField(content string, style lipgloss.Style, fieldID, baseX, baseY int) *SystemInfoAnimatedField {
	// Create a simple tick animation for movement updates
	frames := []string{".", ".", ".", "."} // Just for timing
	fps := 20                              // Animation speed

	return &SystemInfoAnimatedField{
		content:   content,
		style:     style,
		fieldID:   fieldID,
		baseX:     baseX,
		baseY:     baseY,
		animation: NewAnimation(frames, fps),
	}
}

// Start starts the movement animation
func (f *SystemInfoAnimatedField) Start() tea.Cmd {
	return f.animation.Start()
}

// Update updates the animation frame
func (f *SystemInfoAnimatedField) Update(msg tea.Msg) tea.Cmd {
	return f.animation.Update(msg)
}

// SetContent updates the field content
func (f *SystemInfoAnimatedField) SetContent(content string) {
	f.content = content
}

// View renders the styled content
func (f *SystemInfoAnimatedField) View() string {
	return f.style.Render(f.content)
}

// SystemInfoAnimator manages multiple animated fields with coordinated positioning
type SystemInfoAnimator struct {
	fields       []*SystemInfoAnimatedField
	maxWidth     int
	maxHeight    int
	pattern      GroupAnimationPattern
	frame        int
	animationCmd tea.Cmd
}

// NewSystemInfoAnimator creates a new system info animator with coordinated group animations
func NewSystemInfoAnimator() *SystemInfoAnimator {
	// Randomly select a group animation pattern
	patterns := []GroupAnimationPattern{
		WaveFormation,
		FollowTheLeader,
		Bounce,
	}

	selectedPattern := patterns[rand.Intn(len(patterns))]

	return &SystemInfoAnimator{
		fields:    make([]*SystemInfoAnimatedField, 3),
		maxWidth:  80,
		maxHeight: 24,
		pattern:   selectedPattern,
		frame:     0,
	}
}

// InitializeFields sets up the three fields with their styles
func (a *SystemInfoAnimator) InitializeFields(hostnameStyle, kernelStyle, uptimeStyle lipgloss.Style) {
	baseX, baseY := 10, 5 // Starting position

	a.fields[0] = NewSystemInfoAnimatedField("", hostnameStyle, 0, baseX, baseY)
	a.fields[1] = NewSystemInfoAnimatedField("", kernelStyle, 1, baseX, baseY+1)
	a.fields[2] = NewSystemInfoAnimatedField("", uptimeStyle, 2, baseX, baseY+2)
}

// Start begins the coordinated animation
func (a *SystemInfoAnimator) Start() tea.Cmd {
	if len(a.fields) == 0 || a.fields[0] == nil {
		return nil
	}

	// Use the first field's animation timer for all coordination
	a.animationCmd = a.fields[0].Start()
	return a.animationCmd
}

// Update handles animation updates for the entire group
func (a *SystemInfoAnimator) Update(msg tea.Msg) tea.Cmd {
	if len(a.fields) == 0 || a.fields[0] == nil {
		return nil
	}

	// Update the master animation timer
	if cmd := a.fields[0].Update(msg); cmd != nil {
		a.frame++
		a.animationCmd = cmd
		return cmd
	}
	return nil
}

// UpdateValues updates the content of all fields
func (a *SystemInfoAnimator) UpdateValues(hostname, kernel, uptime string) {
	if len(a.fields) >= 3 && a.fields[0] != nil {
		a.fields[0].SetContent("Hostname: " + hostname)
		a.fields[1].SetContent("Kernel: " + kernel)
		a.fields[2].SetContent("Uptime: " + uptime)
	}
}

// GetPositions calculates coordinated positions for all 3 fields based on the group pattern
func (a *SystemInfoAnimator) GetPositions() []Position {
	positions := make([]Position, 3)
	t := float64(a.frame) * 0.20 // Time factor for movement speed

	switch a.pattern {
	case WaveFormation:
		// All three fields create a wave pattern with phase differences
		for i := range 3 {
			phase := float64(i) * math.Pi / 1.5 // Phase offset for each field (spread out over a wave)
			x := a.fields[i].baseX + int(math.Sin(t+phase)*5)
			y := a.fields[i].baseY
			positions[i] = Position{X: x, Y: y}
		}

	case FollowTheLeader:
		// Each field takes turns "leading" by moving right and back, others follow after
		leadDuration := 20 // frames per lead
		totalFields := 3
		leadIndex := (a.frame / leadDuration) % totalFields
		progress := float64(a.frame%leadDuration) / float64(leadDuration)

		for i := range totalFields {
			x := a.fields[i].baseX
			y := a.fields[i].baseY

			if i == leadIndex {
				// Leading field moves right and back
				if progress < 0.5 {
					x += int(8 * (progress * 2)) // Move right
				} else {
					x += int(8 * (1 - (progress-0.5)*2)) // Move back
				}
			} else {
				// Others follow with a delay (start after leader returns)
				followStart := 0.5
				if progress >= followStart {
					followProgress := (progress - followStart) / (1 - followStart)
					if followProgress < 0.5 {
						x += int(8 * (followProgress * 2))
					} else {
						x += int(8 * (1 - (followProgress-0.5)*2))
					}
				}
			}
			positions[i] = Position{X: x, Y: y}
		}

	case Bounce:
		// Each field takes turns "bouncing" from right to left and back
		bounceDuration := 24 // frames per bounce
		totalFields := 3
		bounceIndex := (a.frame / bounceDuration) % totalFields
		progress := float64(a.frame%bounceDuration) / float64(bounceDuration)

		for i := range totalFields {
			x := a.fields[i].baseX
			y := a.fields[i].baseY

			if i == bounceIndex {
				// Leading field bounces from left to right and back
				if progress < 0.5 {
					x += int(float64(a.maxWidth-20) * (progress * 2)) // Move right
				} else {
					x += int(float64(a.maxWidth-20) * (1 - (progress-0.5)*2)) // Move left
				}
			} else {
				// Others stay at base position until their turn
			}
			positions[i] = Position{X: x, Y: y}
		}

	default:
		// Static positions as fallback
		for i := range 3 {
			positions[i] = Position{X: a.fields[i].baseX, Y: a.fields[i].baseY}
		}
	}

	return positions
}

// View renders all fields at their coordinated positions using lipgloss positioning
func (a *SystemInfoAnimator) View() string {
	if len(a.fields) == 0 || a.fields[0] == nil {
		return ""
	}

	positions := a.GetPositions()

	// Create a canvas using lipgloss
	var content strings.Builder

	// Find the bounds of all positions
	minX, minY := positions[0].X, positions[0].Y
	maxX, maxY := positions[0].X, positions[0].Y

	for _, pos := range positions {
		if pos.X < minX {
			minX = pos.X
		}
		if pos.Y < minY {
			minY = pos.Y
		}
		if pos.X > maxX {
			maxX = pos.X
		}
		if pos.Y > maxY {
			maxY = pos.Y
		}
	}

	// Create enough lines to contain all fields
	lines := make([]string, maxY-minY+3)

	// Place each field at its position
	for i, field := range a.fields {
		if field == nil {
			continue
		}

		pos := positions[i]
		lineIndex := pos.Y - minY

		if lineIndex >= 0 && lineIndex < len(lines) {
			// Add spacing to position the field horizontally
			spaces := strings.Repeat(" ", max(0, pos.X-minX))
			fieldContent := field.View()

			if lines[lineIndex] == "" {
				lines[lineIndex] = spaces + fieldContent
			} else {
				// Merge with existing content if there's overlap
				existing := lines[lineIndex]
				if len(existing) <= pos.X-minX {
					lines[lineIndex] = existing + strings.Repeat(" ", pos.X-minX-len(existing)) + fieldContent
				}
			}
		}
	}

	// Join all lines
	for _, line := range lines {
		if line != "" {
			content.WriteString(line)
			content.WriteString("\n")
		}
	}

	return content.String()
}

// Helper function to get max of two integers =^_^=
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
