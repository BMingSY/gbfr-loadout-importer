package main

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
	app := &App{}
	importer := NewBuildURLImportService()
	err := wails.Run(&options.App{
		Title: "GBFR Loadout Importer",
		Width: 980, Height: 760, MinWidth: 760, MinHeight: 600,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 9, G: 16, B: 31, A: 1},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx; importer.startup(ctx) },
		Bind:             []interface{}{app, importer},
	})
	if err != nil {
		fmt.Println("Error:", err)
	}
}
