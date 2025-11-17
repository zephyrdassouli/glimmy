// Package ui/animation provides an animation engine for Glimmy
package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// AnimationComponent represents a reusable animation with configurable frames and framerate
type AnimationComponent struct {
	frames    []string      // The animation frames
	framerate time.Duration // Time between frames
	current   int           // Current frame index
	enabled   bool          // Whether animation is running
	id        int64         // Unique ID for this animation instance
}

// NewAnimation creates a new animation component
var animationInstanceCounter int64

func NewAnimation(frames []string, fps int) *AnimationComponent {
	if len(frames) == 0 {
		frames = []string{"●"} // Default single frame
	}

	framerate := time.Second / time.Duration(fps)
	if fps <= 0 {
		framerate = time.Millisecond * 500 // Default to 2 FPS
	}

	animationInstanceCounter++

	return &AnimationComponent{
		frames:    frames,
		framerate: framerate,
		current:   0,
		enabled:   true,
		id:        animationInstanceCounter,
	}
}

// AnimationTickMsg is sent when the animation should advance to the next frame
type AnimationTickMsg struct {
	AnimationID int64
}

// Start begins the animation and returns the initial tick command
func (a *AnimationComponent) Start() tea.Cmd {
	if !a.enabled || len(a.frames) <= 1 {
		return nil
	}
	return a.tick()
}

// Stop disables the animation
func (a *AnimationComponent) Stop() {
	a.enabled = false
}

// Resume re-enables the animation
func (a *AnimationComponent) Resume() {
	a.enabled = true
}

// IsEnabled returns whether the animation is currently enabled
func (a *AnimationComponent) IsEnabled() bool {
	return a.enabled
}

// Update handles animation tick messages and advances the frame
func (a *AnimationComponent) Update(msg tea.Msg) tea.Cmd {
	if !a.enabled {
		return nil
	}

	switch m := msg.(type) {
	case AnimationTickMsg:
		if m.AnimationID != a.id {
			return nil // Ignore ticks from other animations
		}
		// Advance to next frame (loop back to 0 when reaching the end)
		a.current = (a.current + 1) % len(a.frames)
		// Continue the animation
		return a.tick()
	}

	return nil
}

// View returns the current frame of the animation
func (a *AnimationComponent) View() string {
	if len(a.frames) == 0 {
		return ""
	}
	return a.frames[a.current]
}

// SetFrames updates the animation frames
func (a *AnimationComponent) SetFrames(frames []string) {
	if len(frames) > 0 {
		a.frames = frames
		// Reset current frame if it's out of bounds
		if a.current >= len(frames) {
			a.current = 0
		}
	}
}

// SetFramerate updates the animation speed (in FPS)
func (a *AnimationComponent) SetFramerate(fps int) {
	if fps > 0 {
		a.framerate = time.Second / time.Duration(fps)
	}
}

// GetCurrentFrame returns the index of the current frame
func (a *AnimationComponent) GetCurrentFrame() int {
	return a.current
}

// GetFrameCount returns the total number of frames
func (a *AnimationComponent) GetFrameCount() int {
	return len(a.frames)
}

// tick creates a command that will send an AnimationTickMsg after the framerate duration
func (a *AnimationComponent) tick() tea.Cmd {
	id := a.id
	return tea.Tick(a.framerate, func(t time.Time) tea.Msg {
		return AnimationTickMsg{AnimationID: id}
	})
}
