// Package ui/footer provides a reusable footer component for a Charm style
package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// FooterModel represents the footer bar
// It displays the current page name (left) and available commands (right)
type FooterModel struct {
	pageName string
	commands []string
	styles   *Styles
}

// NewFooter creates a new FooterModel with the given page name and commands
func NewFooter(pageName string, commands []string) *FooterModel {
	return &FooterModel{
		pageName: pageName,
		commands: commands,
		styles:   NewStyles(),
	}
}

// SetCommands updates the commands displayed in the footer
func (f *FooterModel) SetCommands(commands []string) {
	f.commands = commands
}

// SetPageName updates the page name displayed in the footer
func (f *FooterModel) SetPageName(name string) {
	f.pageName = name
}

// View renders the footer as a string
func (f *FooterModel) View(width int) string {
	if width <= 0 {
		return ""
	}

	// Render left (menu title) and right (commands) components
	left := f.styles.FooterTitle.Render(f.pageName)
	// Join commands with a separator
	right := f.styles.FooterCommand.Render(strings.Join(f.commands, " • "))

	// Calculate available space for spacing
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	totalContentWidth := leftWidth + rightWidth

	// Create spacing to fill the remaining width
	spacingWidth := width - totalContentWidth
	if spacingWidth < 0 {
		spacingWidth = 0
	}

	spacing := f.styles.FooterSpacing.Width(spacingWidth).Render("")

	// Join all components horizontally
	row := lipgloss.JoinHorizontal(lipgloss.Top, left, spacing, right)

	// Apply the footer background style to the entire row
	return f.styles.Footer.Width(width).Render(row)
}

// ViewWithAutoPosition renders the footer with automatic positioning at the bottom
func (f *FooterModel) ViewWithAutoPosition(content string, windowWidth, windowHeight int) string {
	// Handle fallback dimensions
	width := windowWidth - 2
	height := windowHeight
	if width <= 0 {
		width = 120 // fallback width
	}
	if height <= 0 {
		height = 30 // fallback height
	}

	// Calculate how many lines are in the content
	lines := strings.Count(content, "\n")

	// Calculate padding needed to push footer to bottom
	// We need to account for:
	// - The content lines
	// - One line for the footer itself
	// - One extra line for proper spacing
	padLines := height - lines - 4
	if padLines < 0 {
		padLines = 0
	}

	// Build the final output with content + padding + footer
	result := content
	result += strings.Repeat("\n", padLines)
	result += f.View(width)

	return result
}

// RenderAtBottom is a convenience method that takes content and window dimensions
// and returns the complete view with the footer positioned at the bottom
func (f *FooterModel) RenderAtBottom(content string, windowWidth, windowHeight int) string {
	return f.ViewWithAutoPosition(content, windowWidth, windowHeight)
}
