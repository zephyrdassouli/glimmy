// Package main provides the entry point for the Glimmy CLI application
//
// Glimmy is a homelab management tool that provides a beautiful terminal \(^o^)/
package main

import (
	"fmt"
	"os"

	"github.com/zephyrdassouli/glimmy/internal/app"
)

var (
	// version is set by the build process using ldflags
	version = "dev"
	// buildTime is set by the build process using ldflags
	buildTime = "unknown"
)

func main() {
	// Create and configure the app
	glimmyApp := app.New(app.Config{
		Version:   version,
		BuildTime: buildTime,
	})

	// Run the app
	if err := glimmyApp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, `Glimmy crashed \(°Ω°)/: %v\n`, err)
		os.Exit(1)
	}
}
