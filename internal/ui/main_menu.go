// Package ui/main_menu provides the main menu for Glimmy (with a slick title) (✿◠‿◠)
package ui

import (
	"fmt"
	"math/rand"

	tea "github.com/charmbracelet/bubbletea"
)

// Package-level variable to store version information
var globalVersion string

// Package-level variable to store the selected title function for the session
var globalTitleFunc func() string

// SetGlobalVersion sets the version information that will be preserved across navigation
func SetGlobalVersion(version string) {
	globalVersion = version
}

// SetGlobalTitleFunc sets the title function that will be used throughout the session
func SetGlobalTitleFunc(titleFunc func() string) {
	globalTitleFunc = titleFunc
}

// InitializeRandomTitle selects a random title function for the entire session
func InitializeRandomTitle() {
	globalTitleFunc = getRandomTitleFunction()
}

// MainMenuConfig holds configuration for the main menu
type MainMenuConfig struct {
	Version string
	Cursor  int
}

// NewMainMenuConfig creates a new main menu config with preserved version
func NewMainMenuConfig(cursor int) MainMenuConfig {
	return MainMenuConfig{
		Version: globalVersion,
		Cursor:  cursor,
	}
}

// MainMenu represents the main menu model
type MainMenu struct {
	config         MainMenuConfig
	choices        []string
	styles         *Styles
	mainMenuStyles *MainMenuStyles
	titleFunc      func() string
	windowWidth    int
	windowHeight   int
}

// Available title functions - add new ones here to expand the pool
var titleFunctions = []func() string{
	Glimmy1,
	Glimmy2,
	Glimmy3,
	Glimmy4,
	Glimmy5,
	Glimmy6,
}

// getRandomTitleFunction returns a randomly selected title function
func getRandomTitleFunction() func() string {
	return titleFunctions[rand.Intn(len(titleFunctions))]
}

// GetContainerLaunchArt returns the currently selected random container launch art
func GetContainerLaunchArt() string {
	return getRandomTitleFunction()()
}

// NewMainMenu creates a new main menu instance
func NewMainMenu(config MainMenuConfig) *MainMenu {
	// Use the globally selected title function, or fallback to Glimmy2 if not set, the spooky one ( º﹃º )
	titleFunc := globalTitleFunc
	if titleFunc == nil {
		titleFunc = Glimmy2
	}

	return &MainMenu{
		config: config,
		choices: []string{
			"Apps",
			"System info",
			"Settings",
		},
		styles:         NewStyles(),
		mainMenuStyles: NewMainMenuStyles(),
		titleFunc:      titleFunc,
	}
}

func NewMainMenuWithInit(config MainMenuConfig) (tea.Model, tea.Cmd) {
	m := NewMainMenu(config)
	return m, m.Init()
}

// Init implements tea.Model
func (m *MainMenu) Init() tea.Cmd {
	return tea.Batch(
		tea.WindowSize(),
	)
}

// Update implements tea.Model
func (m *MainMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Capture window size
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
	}
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {

		case "up", "k":
			if m.config.Cursor > 0 {
				m.config.Cursor--
			}

		case "down", "j":
			if m.config.Cursor < len(m.choices)-1 {
				m.config.Cursor++
			}

		case "enter", " ":
			// Navigate to the selected screen
			switch m.config.Cursor {
			case 0: // Apps menu
				return NewAppsMenuModelWithInit()
			case 1: // System info
				return NewSystemInfoModelWithInit()
			case 2: // View settings
				return NewSettingsModelWithInit()
			}
		}
	}

	return m, nil
}

// View implements tea.Model
func (m *MainMenu) View() string {
	// Title with version info using randomly selected title function
	title := m.titleFunc()
	title += "\n"
	if m.config.Version != "" && m.config.Version != "dev" {
		title += m.styles.DarkMuted.Render(fmt.Sprintf("(v%s)", m.config.Version))
	}

	s := m.styles.Title.Render(title)
	s += "\n\n"

	// Menu items with selection highlight
	for i, choice := range m.choices {
		if m.config.Cursor == i {
			s += m.mainMenuStyles.SelectedMenuItem.Width(m.windowWidth-2).Render(choice) + "\n"
		} else {
			s += m.mainMenuStyles.MenuItem.Width(m.windowWidth-2).Render(choice) + "\n"
		}
	}

	footer := NewFooter("GLIMMY", []string{"↑↓/jk: move", "enter: select"})
	return footer.RenderAtBottom(s, m.windowWidth, m.windowHeight)
}
