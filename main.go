package main

import (
	"embed"
	"log"
	"path/filepath"
	"strings"

	app "Gocut/internal/app"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

//go:embed VERSION
var embeddedVersion string

func main() {
	a := app.NewApp()

	// In-app updater backed by GitHub Releases (matches the tag-driven release workflow).
	gh, _ := github.New(github.Config{
		Repository: "Aswanidev-vs/Gocut",
	})
	// Version comes from ldflags when set, otherwise the embedded VERSION file
	// (the release workflow writes the tag version there before building).
	currentVersion := strings.TrimSpace(embeddedVersion)
	if app.Version != "" && app.Version != "dev" {
		currentVersion = app.Version
	}
	app.Version = currentVersion

	appInstance := application.New(application.Options{
		Name: "Gocut",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.aswanidev.gocut",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				// Bring the running window forward and open any project file
				// passed on the command line of the second instance.
				if mainWindow != nil {
					mainWindow.Restore()
					mainWindow.Show()
					mainWindow.Focus()
				}
				for _, arg := range data.Args {
					if strings.HasSuffix(strings.ToLower(arg), ".gocut") || strings.HasSuffix(strings.ToLower(arg), ".json") {
						if mainWindow != nil {
							mainWindow.SetTitle(filepath.Base(arg))
						}
						a.OpenProjectPath(arg)
					}
				}
			},
		},
		Services: []application.Service{
			application.NewService(a),
			application.NewService(a.Notifier),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	if err := appInstance.Updater.Init(updater.Config{
		CurrentVersion: currentVersion,
		Providers:      []updater.Provider{gh},
	}); err != nil {
		log.Printf("[warn] updater init: %v", err)
	}

	// Native application menu (accelerators mirror the in-app shortcuts).
	menu := appInstance.Menu.New()
	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("New Project").SetAccelerator("CmdOrCtrl+N").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:new-project") })
	fileMenu.Add("Open Project...").SetAccelerator("CmdOrCtrl+O").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:open-project") })
	fileMenu.Add("Save").SetAccelerator("CmdOrCtrl+S").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:save") })
	fileMenu.AddSeparator()
	fileMenu.Add("Export...").SetAccelerator("CmdOrCtrl+E").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:export") })
	fileMenu.AddSeparator()
	fileMenu.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(ctx *application.Context) { appInstance.Quit() })

	editMenu := menu.AddSubmenu("Edit")
	editMenu.Add("Undo").SetAccelerator("CmdOrCtrl+Z").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:undo") })
	editMenu.Add("Redo").SetAccelerator("CmdOrCtrl+Y").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:redo") })

	viewMenu := menu.AddSubmenu("View")
	for _, ws := range []struct{ label, id string }{{"Edit", "edit"}, {"Design", "design"}, {"Color", "color"}, {"Audio", "audio"}} {
		ws := ws
		viewMenu.Add(ws.label).OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:workspace", ws.id) })
	}

	projectMenu := menu.AddSubmenu("Project")
	projectMenu.Add("Project Settings...").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:project-settings") })
	projectMenu.Add("Check for Updates...").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:check-updates") })

	helpMenu := menu.AddSubmenu("Help")
	helpMenu.Add("Keyboard Shortcuts").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:shortcuts") })
	helpMenu.Add("About Gocut").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:about") })

	appInstance.Menu.Set(menu)

	mainWindow = appInstance.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Gocut",
		Width:            1280,
		Height:           800,
		MinWidth:         960,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(22, 22, 23),
		URL:              "/",
		EnableFileDrop:   true,
		UseApplicationMenu: true,
		Windows: application.WindowsWindow{
			// Wails v3's owner-drawn dark menu bar clips/overlaps the WebView
			// on Windows at non-100% DPI. The app ships its own TopBar and
			// keyboard shortcuts, so keep the native menu off on Windows.
			DisableMenu: true,
		},
	})
	mainWindow.OnWindowEvent(application.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		if len(files) == 0 {
			return
		}
		appInstance.Event.Emit("files-dropped", map[string]interface{}{"files": files})
	})

	// System tray
	tray := appInstance.SystemTray.New()
	tray.SetIcon(appIcon)
	tray.SetLabel("Gocut")
	trayMenu := appInstance.Menu.New()
	trayMenu.Add("Show Gocut").OnClick(func(ctx *application.Context) {
		mainWindow.Show()
		mainWindow.Focus()
	})
	trayMenu.Add("New Project").OnClick(func(ctx *application.Context) { appInstance.Event.Emit("menu:new-project") })
	trayMenu.AddSeparator()
	trayMenu.Add("Quit").OnClick(func(ctx *application.Context) { appInstance.Quit() })
	tray.SetMenu(trayMenu)

	// Global shortcut to surface the window
	if err := appInstance.GlobalShortcut.Register("CmdOrCtrl+Shift+G", func() {
		mainWindow.Show()
		mainWindow.Focus()
	}); err != nil {
		log.Printf("[warn] global shortcut: %v", err)
	}

	if err := appInstance.Run(); err != nil {
		log.Fatal(err)
	}
}

var mainWindow *application.WebviewWindow
