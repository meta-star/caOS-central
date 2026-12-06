// caOS-central - The UI System for caOS
// (c) 2023 Star Inc.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/meta-star/caOS-central/internal/app"
	"github.com/meta-star/caOS-central/internal/config"
	"github.com/meta-star/caOS-central/internal/kernel"
)

// Wails uses Go's `embed` package to embed the frontend build output
// (view/dist, produced by `npm run build` in view/) into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Load configuration (.env) and start enabled kernel modules
	// (HTTP server, daemon unix-socket client, ...).
	cfg := config.MustLoad()
	kernel.Start(cfg)

	// Create the Wails application.
	a := application.New(application.Options{
		Name:        "caOS-central",
		Description: "The UI System for caOS",
		Services: []application.Service{
			application.NewService(app.New(cfg)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Linux: application.LinuxOptions{
			ProgramName: "caOS-central",
		},
	})

	// Create the main window.
	a.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "caOS-central",
		Width:            1280,
		Height:           800,
		MinWidth:         800,
		MinHeight:        480,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
