// Package ui/styles defines and initializes styles for the terminal UI using lipgloss
package ui

import (
	"github.com/charmbracelet/lipgloss"
)

type Styles struct {
	Title              lipgloss.Style
	MenuItem           lipgloss.Style
	SelectedMenuItem   lipgloss.Style
	UnSelectedMenuItem lipgloss.Style
	Footer             lipgloss.Style
	FooterTitle        lipgloss.Style
	FooterCommand      lipgloss.Style
	FooterSpacing      lipgloss.Style
	Error              lipgloss.Style
	Success            lipgloss.Style
	Info               lipgloss.Style
	Warning            lipgloss.Style
	Muted              lipgloss.Style
	DarkMuted          lipgloss.Style
	Secondary          lipgloss.Style
}

var Colors = struct {
	Foreground lipgloss.Color
	Background lipgloss.Color
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
	Info       lipgloss.Color
	Muted      lipgloss.Color
	DarkMuted  lipgloss.Color
	Footer     lipgloss.Color
}{
	Foreground: lipgloss.Color("224"),
	Background: lipgloss.Color("235"),
	Primary:    lipgloss.Color("197"),
	Secondary:  lipgloss.Color("211"),
	Success:    lipgloss.Color("216"),
	Warning:    lipgloss.Color("208"),
	Error:      lipgloss.Color("160"),
	Info:       lipgloss.Color("204"),
	Muted:      lipgloss.Color("246"),
	DarkMuted:  lipgloss.Color("240"),
	Footer:     lipgloss.Color("242"),
}

func NewStyles() *Styles {
	return &Styles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Primary)).
			Bold(true).
			Padding(1, 2).
			MarginBottom(1),

		MenuItem: lipgloss.NewStyle().
			PaddingLeft(2).
			Foreground(lipgloss.Color(Colors.Secondary)),

		SelectedMenuItem: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Foreground)).
			Background(lipgloss.Color(Colors.Secondary)).
			PaddingLeft(2).
			Bold(true),

		UnSelectedMenuItem: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Success)).
			PaddingLeft(2).
			Bold(true),

		Footer: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Footer)).
			Margin(1).
			Padding(0, 1, 0, 0),

		FooterTitle: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Primary)).
			Foreground(lipgloss.Color(Colors.Foreground)).
			Bold(true).
			Padding(0, 1),

		FooterCommand: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Foreground)).
			Background(lipgloss.Color(Colors.Footer)).
			Padding(0, 1),

		FooterSpacing: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Footer)),

		Error: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Error)).
			Bold(true),

		Success: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Success)).
			Bold(true),

		Info: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Info)).
			PaddingLeft(2).
			Bold(true).
			Italic(true),

		Warning: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Warning)).
			Bold(true),

		Muted: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Muted)),

		DarkMuted: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.DarkMuted)),

		Secondary: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)),
	}
}

type MainMenuStyles struct {
	Title            lipgloss.Style
	MenuItem         lipgloss.Style
	SelectedMenuItem lipgloss.Style
}

func NewMainMenuStyles() *MainMenuStyles {
	return &MainMenuStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Primary)).
			Bold(true).
			Padding(1, 2).
			MarginBottom(1),

		MenuItem: lipgloss.NewStyle().
			Padding(0, 4).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Secondary)).
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(false),

		SelectedMenuItem: lipgloss.NewStyle().
			Padding(0, 4).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Primary)).
			Foreground(lipgloss.Color(Colors.Primary)).
			Bold(true),
	}
}

type AppsMenuStyles struct {
	Title           lipgloss.Style
	MainBar         lipgloss.Style
	SelectedMainBar lipgloss.Style
	InfoBar         lipgloss.Style
	Description     lipgloss.Style
	Status          lipgloss.Style
	SelectedStatus  lipgloss.Style
}

func NewAppsMenuStyles() *AppsMenuStyles {
	return &AppsMenuStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Foreground)).
			Bold(true),

		Description: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Muted)).
			Italic(true),

		Status: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		SelectedStatus: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Primary)).
			Bold(true),

		MainBar: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Foreground)).
			Padding(0, 1).
			Bold(false).
			Height(2).
			AlignHorizontal(lipgloss.Left).
			AlignVertical(lipgloss.Top).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		SelectedMainBar: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Primary)).
			Padding(0, 1).
			Bold(true).
			Height(2).
			AlignHorizontal(lipgloss.Left).
			AlignVertical(lipgloss.Top).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Primary)),

		InfoBar: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Muted)).
			Bold(true).
			Height(1).
			AlignHorizontal(lipgloss.Left).
			AlignVertical(lipgloss.Top).
			BorderBottom(true).
			Border(lipgloss.NormalBorder(), false, false, true).
			BorderForeground(lipgloss.Color(Colors.Muted)),
	}
}

type SystemInfoStyles struct {
	Hostname         lipgloss.Style
	Kernel           lipgloss.Style
	Uptime           lipgloss.Style
	Power            lipgloss.Style
	PowerContainer   lipgloss.Style
	Load             lipgloss.Style
	LoadContainer    lipgloss.Style
	Network          lipgloss.Style
	NetworkContainer lipgloss.Style
	Storage          lipgloss.Style
	StorageContainer lipgloss.Style
	Memory           lipgloss.Style
	MemoryContainer  lipgloss.Style
	Disk             lipgloss.Style
}

func NewSystemInfoStyles() *SystemInfoStyles {
	return &SystemInfoStyles{
		Hostname: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Error)).
			Foreground(lipgloss.Color(Colors.Foreground)).
			PaddingLeft(1).
			PaddingRight(1).
			Italic(true),

		Kernel: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Primary)).
			Foreground(lipgloss.Color(Colors.Foreground)).
			PaddingLeft(1).
			PaddingRight(1).
			Italic(true),

		Uptime: lipgloss.NewStyle().
			Background(lipgloss.Color(Colors.Info)).
			Foreground(lipgloss.Color(Colors.Foreground)).
			PaddingLeft(1).
			PaddingRight(1).
			Italic(true),

		Storage: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		StorageContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		Memory: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		MemoryContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		Power: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		Load: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		PowerContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		LoadContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		Network: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Secondary)).
			Bold(true),

		NetworkContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			BorderForeground(lipgloss.Color(Colors.Secondary)),

		Disk: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.DarkMuted)),
	}
}

type SettingsStyles struct {
	Title                 lipgloss.Style
	SectionTab            lipgloss.Style
	SelectedSectionTab    lipgloss.Style
	StatsContainer        lipgloss.Style
	InterfaceItem         lipgloss.Style
	SelectedInterfaceItem lipgloss.Style
	DetailsContainer      lipgloss.Style
	StatusActive          lipgloss.Style
	StatusInactive        lipgloss.Style
	SystemSetting         lipgloss.Style
	SelectedSystemSetting lipgloss.Style
}

func NewSettingsStyles() *SettingsStyles {
	return &SettingsStyles{
		Title: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Primary)).
			Bold(true).
			MarginBottom(1),

		SectionTab: lipgloss.NewStyle().
			PaddingLeft(1).
			PaddingRight(1).
			Foreground(lipgloss.Color(Colors.Secondary)),

		SelectedSectionTab: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Background)).
			Background(lipgloss.Color(Colors.Secondary)).
			PaddingLeft(1).
			PaddingRight(1).
			Bold(true),

		StatsContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Info)).
			Padding(0, 1).
			MarginBottom(1),

		InterfaceItem: lipgloss.NewStyle().
			Padding(0, 1),

		SelectedInterfaceItem: lipgloss.NewStyle().
			Padding(0, 1).
			Background(lipgloss.Color(Colors.Info)).
			Foreground(lipgloss.Color(Colors.Background)),

		DetailsContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Info)).
			Padding(1, 2),

		StatusActive: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Success)),

		StatusInactive: lipgloss.NewStyle().
			Foreground(lipgloss.Color(Colors.Error)),

		SystemSetting: lipgloss.NewStyle().
			Padding(1, 1),

		SelectedSystemSetting: lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(lipgloss.Color(Colors.Info)).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(Colors.Info)).
			Bold(true),
	}
}
