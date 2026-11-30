package main

import (
	"embed"
	"log/slog"
	"os"
	"path/filepath"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	bolt "go.etcd.io/bbolt"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/build
var assets embed.FS

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[ModSaved]("mod-update")
	application.RegisterEvent[string]("mod-removed")
	application.RegisterEvent[map[int]ModSaved]("mods-loaded")
	application.RegisterEvent[DataProgress]("mod-download-progress")
	application.RegisterEvent[Setting]("setting-updated")
	application.RegisterEvent[ProcessEvent]("process-event")
	application.RegisterEvent[Preset]("group-update")
	application.RegisterEvent[uint64]("group-removed")
	application.RegisterEvent[string]("ini-file-updated")
	application.RegisterEvent[ModUpdate](EventModUpdateChanged)
	application.RegisterEvent[string](EventModUpdateDeleted)
	application.RegisterEvent[any](EventUpdatesCheckFinished)
	application.RegisterEvent[any](EventUpdatesCheckStarted)
	application.RegisterEvent[LogEntry]("log")
}

func main() {

	sink := NewLogSink(os.Stderr)
	log.SetFlags(0)

	logger := slog.New(teeHandler{
		next: slog.NewTextHandler(os.Stderr, nil),
		sink: sink,
	})
	slog.SetDefault(logger)

	configDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}

	appDir := filepath.Join(configDir, "mod_dini")
	os.MkdirAll(appDir, 0600)

	db, err := bolt.Open(filepath.Join(appDir, "dini.db"), 0600, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := application.New(application.Options{
		Name:        "mod_dini",
		Description: "hey mr dini",
		Services:    []application.Service{},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	sink.SetEmitter(func(e LogEntry) {
		app.Event.Emit("log", e)
	})

	app.RegisterService(application.NewService(NewModService(app, db)))

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "mod_dini",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:            1000,
		Height:           618,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}
