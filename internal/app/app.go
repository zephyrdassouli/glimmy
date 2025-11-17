// Package app provides the core app logic for Glimmy
//
// This package orchestrates the different components of the app ᕦ(o﹏o)ᕥ
package app

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"
	"github.com/zephyrdassouli/glimmy/internal/ui"
)

// Config holds the app configuration
type Config struct {
	Version   string
	BuildTime string
}

// App represents the main app instance
type App struct {
	config Config
}

// New creates a new app instance with the given configuration
func New(config Config) *App {
	return &App{
		config: config,
	}
}

// Run starts the app and handles the main event loop
func (a *App) Run() error {

	out := termenv.NewOutput(os.Stdout)

	// Remember current background to restore later
	orig := out.BackgroundColor()

	// Try to set the default background (OSC 11). Works on many modern terminals.
	out.SetBackgroundColor(termenv.ColorProfile().Color(string(ui.Colors.Background)))
	defer out.SetBackgroundColor(orig) // restore on exit

	out.HideCursor()
	defer out.ShowCursor()

	// Set the global version for the UI package
	ui.SetGlobalVersion(a.config.Version)

	// Initialize random title selection for this session
	ui.InitializeRandomTitle()

	// Create the main UI model
	model := ui.NewMainMenu(ui.MainMenuConfig{
		Version: a.config.Version,
		Cursor:  0,
	})

	// Create and run the Bubble Tea program
	program := tea.NewProgram(
		model,
		tea.WithAltScreen(), // Use alternate screen buffer
	)

	// Run the program and handle any errors
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("failed to run TUI program: %w", err)
	}

	return nil
}

// Version returns the app version
func (a *App) Version() string {
	return a.config.Version
}

// BuildTime returns the build time
func (a *App) BuildTime() string {
	return a.config.BuildTime
}
