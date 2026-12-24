// Command ruhzeit is the macOS break-reminder application. It is a thin
// entry-point that wires together the configuration store, scheduler,
// macOS bridge, and Wails runtime.
package main

import (
	"embed"
	"log/slog"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ruhzeit/internal/breakapp"
	"ruhzeit/internal/clock"
	"ruhzeit/internal/config"
	"ruhzeit/internal/i18n"
	plog "ruhzeit/internal/log"
	"ruhzeit/internal/platform"
	"ruhzeit/internal/scheduler"
	"ruhzeit/internal/stats"
	"ruhzeit/internal/tips"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	logFile := plog.Init(slog.LevelInfo)
	if logFile != nil {
		defer func() { _ = logFile.Close() }()
	}

	cfgPath, err := config.DefaultPath()
	if err != nil {
		slog.Error("locate config", "err", err)
		return
	}
	// One-time forward migration from the old Pausa data directory so
	// existing users keep their settings and stats after the rename.
	if err := config.MigrateLegacyData(filepath.Dir(cfgPath)); err != nil {
		slog.Warn("migrate legacy data", "err", err)
	}
	cfgStore, err := config.Open(cfgPath)
	if err != nil {
		// Non-fatal; defaults are in use.
		slog.Warn("open config", "err", err, "path", cfgPath)
	}

	cfgSub := cfgStore.Subscribe()
	catalog := tips.NewCatalog()
	busySrc := platform.NewBusySource()
	clk := clock.New()
	sched := scheduler.New(
		clk,
		cfgStore.Get(),
		cfgSub,
		platform.NewIdleSource(),
		busySrc,
	)

	var statsStore *stats.Store
	if statsPath, serr := stats.DefaultPath(); serr != nil {
		slog.Warn("locate stats file", "err", serr)
	} else if statsStore, serr = stats.Open(statsPath, clk); serr != nil {
		// Non-fatal; the returned store is still usable.
		slog.Warn("open stats", "err", serr, "path", statsPath)
	}

	app := breakapp.New(cfgStore, sched, catalog, busySrc, statsStore)

	lang := i18n.Resolve(cfgStore.Get().General.Language, platform.SystemLanguage())

	services := []application.Service{application.NewService(app)}
	services = append(services, platform.NotificationServices()...)

	wailsApp := application.New(application.Options{
		Name:        "Ruhzeit",
		Description: i18n.T(lang, "about.message"),
		Services:    services,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			// Activation policy is switched once the runtime is ready (and
			// again from SaveConfig) so the window still launches and
			// activates normally, matching the previous behavior.
			// macOS stays alive as a menu-bar app when its window is closed.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: false,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: false,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.yuseferi.ruhzeit",
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				app.FocusExisting()
			},
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "Ruhzeit",
		Width:     640,
		Height:    720,
		MinWidth:  560,
		MinHeight: 640,
		Frameless: true,
		// v2's frameless macOS window had no titlebar or traffic lights. The
		// v3 frameless window keeps the native window buttons unless hidden.
		CloseButtonState:      application.ButtonHidden,
		MinimiseButtonState:   application.ButtonHidden,
		MaximiseButtonState:   application.ButtonHidden,
		FullscreenButtonState: application.ButtonHidden,
		BackgroundColour:      application.NewRGB(17, 24, 39),
		URL:                   "/",
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBar{
				AppearsTransparent: true,
				HideTitle:          true,
				FullSizeContent:    true,
			},
		},
	})

	wailsApp.Menu.SetApplicationMenu(buildAppMenu(app, lang))

	if err := wailsApp.Run(); err != nil {
		slog.Error("wails run", "err", err)
	}
}

// buildAppMenu constructs the macOS menu bar (the one at the top of the
// screen, not the status item). Most operations live in the status bar; this
// menu provides standard shortcuts.
func buildAppMenu(app *breakapp.App, lang string) *application.Menu {
	m := application.NewMenu()
	m.AddRole(application.AppMenu)

	file := m.AddSubmenu(i18n.T(lang, "menu.file"))
	pref := file.Add(i18n.T(lang, "menu.preferences"))
	pref.SetAccelerator("cmd+,")
	pref.OnClick(func(_ *application.Context) { app.OpenPreferences() })
	file.AddSeparator()
	quit := file.Add(i18n.T(lang, "menu.quit"))
	quit.SetAccelerator("cmd+q")
	quit.OnClick(func(_ *application.Context) { app.QuitApp() })

	br := m.AddSubmenu(i18n.T(lang, "menu.breaks"))
	take := br.Add(i18n.T(lang, "menu.takeBreak"))
	take.SetAccelerator("cmd+b")
	take.OnClick(func(_ *application.Context) { app.TakeBreakNow() })
	skip := br.Add(i18n.T(lang, "menu.skipBreak"))
	skip.SetAccelerator("cmd+shift+s")
	skip.OnClick(func(_ *application.Context) { app.SkipBreak() })
	postpone := br.Add(i18n.T(lang, "menu.postponeBreak"))
	postpone.SetAccelerator("cmd+shift+p")
	postpone.OnClick(func(_ *application.Context) { app.PostponeBreak() })
	br.AddSeparator()
	pause := br.Add(i18n.T(lang, "menu.pause"))
	pause.SetAccelerator("cmd+p")
	pause.OnClick(func(_ *application.Context) { app.PauseBreaks() })
	resume := br.Add(i18n.T(lang, "menu.resume"))
	resume.SetAccelerator("cmd+r")
	resume.OnClick(func(_ *application.Context) { app.ResumeBreaks() })
	br.AddSeparator()
	reset := br.Add(i18n.T(lang, "menu.reset"))
	reset.OnClick(func(_ *application.Context) { app.ResetBreaks() })

	m.AddRole(application.EditMenu)
	return m
}
