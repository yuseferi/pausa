// Command ruhzeit is the macOS break-reminder application. It is a thin
// entry-point that wires together the configuration store, scheduler,
// macOS bridge, and Wails runtime.
package main

import (
	"embed"
	"log/slog"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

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
	appMenu := buildAppMenu(app, lang)

	err = wails.Run(&options.App{
		Title:     "Ruhzeit",
		Width:     640,
		Height:    720,
		MinWidth:  560,
		MinHeight: 640,
		// macOS keeps running as a menu-bar app when the window closes, so the
		// close button hides it. Without a tray to restore it from, closing
		// must quit instead of stranding a hidden app.
		HideWindowOnClose: platform.Caps.SystemTray,
		StartHidden:       false,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Menu:             appMenu,
		BackgroundColour: &options.RGBA{R: 17, G: 24, B: 39, A: 1},
		OnStartup:        app.Startup,
		OnDomReady:       app.DomReady,
		OnShutdown:       app.Shutdown,
		// Prevent a second launch from spinning up a second status item,
		// busy sampler, and scheduler. Instead, surface the existing window.
		// UniqueId matches the bundle identifier so the lock and the app
		// identity stay in sync.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.yuseferi.ruhzeit",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				app.FocusExisting()
			},
		},
		Bind:      []interface{}{app},
		Frameless: true,
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: true,
				HideTitle:                  true,
				HideTitleBar:               true,
				FullSizeContent:            true,
			},
			About: &mac.AboutInfo{
				Title:   "Ruhzeit",
				Message: i18n.T(lang, "about.message"),
			},
		},
	})
	if err != nil {
		slog.Error("wails run", "err", err)
	}
}

// buildAppMenu constructs the macOS menu bar (the one at the top of the
// screen, not the status item). Most operations live in the status bar; this
// menu provides standard shortcuts.
func buildAppMenu(app *breakapp.App, lang string) *menu.Menu {
	m := menu.NewMenu()
	m.Append(menu.AppMenu())

	file := m.AddSubmenu(i18n.T(lang, "menu.file"))
	file.AddText(i18n.T(lang, "menu.preferences"), keys.CmdOrCtrl(","), func(_ *menu.CallbackData) {
		app.OpenPreferences()
	})
	file.AddSeparator()
	file.AddText(i18n.T(lang, "menu.quit"), keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		app.QuitApp()
	})

	br := m.AddSubmenu(i18n.T(lang, "menu.breaks"))
	br.AddText(i18n.T(lang, "menu.takeBreak"), keys.CmdOrCtrl("b"), func(_ *menu.CallbackData) {
		app.TakeBreakNow()
	})
	br.AddText(i18n.T(lang, "menu.skipBreak"), keys.Combo("s", keys.CmdOrCtrlKey, keys.ShiftKey), func(_ *menu.CallbackData) {
		app.SkipBreak()
	})
	br.AddText(i18n.T(lang, "menu.postponeBreak"), keys.Combo("p", keys.CmdOrCtrlKey, keys.ShiftKey), func(_ *menu.CallbackData) {
		app.PostponeBreak()
	})
	br.AddSeparator()
	br.AddText(i18n.T(lang, "menu.pause"), keys.CmdOrCtrl("p"), func(_ *menu.CallbackData) {
		app.PauseBreaks()
	})
	br.AddText(i18n.T(lang, "menu.resume"), keys.CmdOrCtrl("r"), func(_ *menu.CallbackData) {
		app.ResumeBreaks()
	})
	br.AddSeparator()
	br.AddText(i18n.T(lang, "menu.reset"), nil, func(_ *menu.CallbackData) {
		app.ResetBreaks()
	})

	m.Append(menu.EditMenu())
	return m
}
