// Package ui/ascii_animation provides frames for ASCII animations (to use with ui/animation)
package ui

// SpinnerFrames returns a classic spinner animation
func SpinnerFrames() []string {
	return []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
}

// DotsFrames returns a boring loading dots animation
func DotsFrames() []string {
	return []string{"   ", ".  ", ".. ", "...", " ..", "  ."}
}

// BouncingBallFrames returns a bouncing ball animation
func BouncingBallFrames() []string {
	return []string{
		"●      ",
		" ●     ",
		"  ●    ",
		"   ●   ",
		"    ●  ",
		"     ● ",
		"      ●",
		"     ● ",
		"    ●  ",
		"   ●   ",
		"  ●    ",
		" ●     ",
	}
}

// PulseFrames returns a pulsing circle animation
func PulseFrames() []string {
	return []string{"●", "○", "◯", "○"}
}

// ArrowFrames returns a rotating arrow animation
func ArrowFrames() []string {
	return []string{"↑", "↗", "→", "↘", "↓", "↙", "←", "↖"}
}

// WaveFrames returns a wave animation
func WaveFrames() []string {
	return []string{
		"▁▁▁▁▁▁▁",
		"▂▁▁▁▁▁▁",
		"▃▂▁▁▁▁▁",
		"▄▃▂▁▁▁▁",
		"▅▄▃▂▁▁▁",
		"▆▅▄▃▂▁▁",
		"▇▆▅▄▃▂▁",
		"█▇▆▅▄▃▂",
		"▆█▇▆▅▄▃",
		"▅▆█▇▆▅▄",
		"▄▅▆█▇▆▅",
		"▃▄▅▆█▇▆",
		"▂▃▄▅▆█▇",
		"▁▂▃▄▅▆█",
		"▁▁▂▃▄▅▆",
		"▁▁▁▂▃▄▅",
		"▁▁▁▁▂▃▄",
		"▁▁▁▁▁▂▃",
		"▁▁▁▁▁▁▂",
	}
}
