// Package ui/ascii_widgets provides ASCII widgets for Glimmy (no shit)
package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
)

// NewStorageWidget creates a new storage widget
func NewStorageWidget(label string, used, total float64, barWidth int) *StorageWidget {
	prog := progress.New(
		// I don't know how to not hardcode this one T_T
		progress.WithGradient("#ff87af", "#d70000"),
		progress.WithoutPercentage(), // Remove percentage
	)
	prog.Width = barWidth
	return &StorageWidget{
		label:    label,
		used:     used,
		total:    total,
		styles:   NewStyles(),
		barWidth: barWidth,
		progress: prog,
	}
}

// SetUsage sets the used storage and updates the progress bar
func (s *StorageWidget) SetUsage(used, total float64) tea.Cmd {
	s.used = used
	s.total = total
	percent := 0.0
	if total > 0 {
		percent = used / total
	}
	return s.progress.SetPercent(percent)
}

// Update handles progress bar updates
func (s *StorageWidget) Update(msg tea.Msg) (*StorageWidget, tea.Cmd) {
	switch msg := msg.(type) {
	case progress.FrameMsg:
		progressModel, cmd := s.progress.Update(msg)
		s.progress = progressModel.(progress.Model)
		return s, cmd
	}
	return s, nil
}

// View renders the storage widget
func (s *StorageWidget) View() string {
	usedStr := fmt.Sprintf("%.1f GB", s.used)
	totalStr := fmt.Sprintf("%.1f GB", s.total)
	bar := s.progress.View()
	return fmt.Sprintf(
		"%s\n%s\n%s",
		s.styles.Muted.Render(s.label),
		s.styles.Muted.Render(fmt.Sprintf("%s / %s (%.1f%%)", usedStr, totalStr, s.progress.Percent()*100)),
		bar,
	)
}

// StorageWidget displays storage usage as a graphical widget
type StorageWidget struct {
	label    string
	used     float64 // Used storage in GB
	total    float64 // Total storage in GB
	barWidth int
	styles   *Styles
	progress progress.Model
}

// BouncyProgressBar represents a progress bar
type BouncyProgressBar struct {
	progress       progress.Model
	currentPercent float64
}

// NewBouncyProgressBar creates a new progress bar that is bouncy・ﾟ✧
func NewBouncyProgressBar(width int) *BouncyProgressBar {
	// Yeah, hardcoded colors again :/
	prog := progress.New(progress.WithGradient("#ff87af", "#d70000"))
	prog.Width = width

	return &BouncyProgressBar{
		progress: prog,
	}
}

// SetPercent sets the progress percentage
func (b *BouncyProgressBar) SetPercent(percent float64) tea.Cmd {
	b.currentPercent = percent
	return b.progress.SetPercent(percent)
}

// Update handles the progress bar updates
func (b *BouncyProgressBar) Update(msg tea.Msg) (*BouncyProgressBar, tea.Cmd) {
	b.progress.SetSpringOptions(20.0, 0.3)

	switch b.progress.Percent() {
	case 1:
		b.progress.SetSpringOptions(10.0, 1)
	}

	switch msg := msg.(type) {

	case progress.FrameMsg:
		progressModel, cmd := b.progress.Update(msg)
		b.progress = progressModel.(progress.Model)
		return b, cmd
	}

	return b, nil
}

// View renders the progress bar
func (b *BouncyProgressBar) View() string {
	return b.progress.View()
}
