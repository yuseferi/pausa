// Package breakapp wires together the scheduler, configuration store, tip
// catalog, and macOS bridge into a single Wails-bindable type. It is the
// thin facade exposed to JavaScript and the only file that imports the
// Wails runtime.
package breakapp

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	application "github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"ruhzeit/internal/config"
	"ruhzeit/internal/i18n"
	"ruhzeit/internal/platform"
	"ruhzeit/internal/scheduler"
	"ruhzeit/internal/stats"
	"ruhzeit/internal/tips"
	"ruhzeit/internal/update"
	"ruhzeit/internal/version"
)

// Status-bar menu item tags. Negative numbers reserved for internal use.
const (
	tagNextBreak platform.MenuTag = 1
	tagTakeBreak platform.MenuTag = 2
	tagPause     platform.MenuTag = 3
	tagResume    platform.MenuTag = 4
	tagShow      platform.MenuTag = 5
	tagPrefs     platform.MenuTag = 6
	tagQuit      platform.MenuTag = 7
	tagReset     platform.MenuTag = 8
)

// App is the Wails-bound application object. It owns the scheduler,
// configuration store, and tip catalog; coordinates UI updates; and
// translates native macOS events (status-bar clicks, notification actions)
// into scheduler commands.
type App struct {
	ctx       context.Context
	cancelCtx context.CancelFunc

	cfg    *config.Store
	sched  *scheduler.Scheduler
	tips   *tips.Catalog
	busy   platform.BusySource
	status platform.StatusBar
	stats  *stats.Store

	// statsQueue decouples the scheduler actor from disk writes. The actor's
	// sink only enqueues; a background goroutine drains it into stats.Store.
	// statsFlush asks that writer to drain everything queued so far, so the
	// UI never reads a history that lags behind the event it just saw.
	statsQueue chan scheduler.StatsEvent
	statsFlush chan chan struct{}
	statsWG    sync.WaitGroup

	// nativeOnce guards setupStatusBar / setupNotifications so they're only
	// invoked the first time the frontend runtime is ready.
	nativeOnce sync.Once

	// Wails v3 application and main window, populated in ServiceStartup.
	wailsApp *application.App
	window   application.Window

	// Last-known break duration so the front-end can render the right
	// initial state if it loads mid-break.
	mu              sync.RWMutex
	currentBreakDur time.Duration
	currentTip      tips.Tip

	// lastBarTitle dedupes menu-bar title updates. Only touched by the
	// eventPump goroutine.
	lastBarTitle string
	lastMenuLang string
}

// New constructs an App. Startup is driven by Wails service lifecycle hooks.
// statsStore may be nil (for example if the stats path could not be
// resolved), in which case break history is simply not persisted.
func New(cfg *config.Store, sched *scheduler.Scheduler, catalog *tips.Catalog, busy platform.BusySource, statsStore *stats.Store) *App {
	a := &App{
		cfg:   cfg,
		sched: sched,
		tips:  catalog,
		busy:  busy,
		stats: statsStore,
	}
	if statsStore != nil {
		a.statsQueue = make(chan scheduler.StatsEvent, 256)
		a.statsFlush = make(chan chan struct{})
		sched.SetStatsSink(func(ev scheduler.StatsEvent) {
			select {
			case a.statsQueue <- ev:
			default:
				// Never block the scheduler actor; 256 queued events is far
				// beyond normal break cadence.
				slog.Warn("stats queue full; dropping event", "kind", ev.Kind)
			}
		})
	}
	return a
}

// ---------- Wails lifecycle ----------

// emit publishes a Wails event to the frontend.
func (a *App) emit(name string, data ...any) {
	if app := a.getWailsApp(); app != nil {
		app.Event.Emit(name, data...)
	}
}

func (a *App) getWailsApp() *application.App {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.wailsApp
}

func (a *App) getWindow() application.Window {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.window
}

func (a *App) showWindow() {
	if w := a.getWindow(); w != nil {
		w.Show()
	}
}

// ServiceStartup is invoked by Wails v3 when the application starts. It
// starts the pure-Go scheduler and event pump; native AppKit setup is
// deferred until the frontend runtime reports ready.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	ctx, cancel := context.WithCancel(ctx)
	a.ctx = ctx
	a.cancelCtx = cancel

	app := application.Get()
	a.mu.Lock()
	a.wailsApp = app
	a.mu.Unlock()

	if app != nil {
		if w, ok := app.Window.GetByName("main"); ok {
			a.mu.Lock()
			a.window = w
			a.mu.Unlock()
			w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
				a.onRuntimeReady()
			})
			// On platforms with a tray/menu-bar surface, closing the window
			// hides it instead of destroying it. Use a hook (not OnWindowEvent)
			// because the default WindowClosing listener runs in a goroutine
			// and only synchronous hooks can cancel it. On Windows/Linux
			// closing quits the app (no tray yet).
			if platform.Caps.SystemTray {
				w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
					e.Cancel()
					w.Hide()
				})
			}
		}
	}

	if a.stats != nil {
		a.statsWG.Add(1)
		go a.runStatsWriter()
	}
	a.sched.Start(ctx)
	go a.eventPump(ctx)
	return nil
}

// runStatsWriter drains the stats queue into the on-disk store. It runs
// until Shutdown closes the queue after the scheduler has stopped. Flush
// requests drain anything already queued before acknowledging.
func (a *App) runStatsWriter() {
	defer a.statsWG.Done()
	record := func(ev scheduler.StatsEvent) {
		err := a.stats.Record(stats.Event{
			At:              ev.At,
			Kind:            stats.Kind(ev.Kind),
			BreakKind:       string(ev.BreakKind),
			DurationSeconds: ev.DurationSeconds,
		})
		if err != nil {
			slog.Warn("record break stats", "err", err, "kind", ev.Kind)
		}
	}
	for {
		select {
		case ev, ok := <-a.statsQueue:
			if !ok {
				return
			}
			record(ev)
		case done := <-a.statsFlush:
			for {
				select {
				case ev, ok := <-a.statsQueue:
					if !ok {
						close(done)
						return
					}
					record(ev)
				default:
					close(done)
					goto next
				}
			}
		}
	next:
	}
}

// onRuntimeReady runs once the JS side is ready to receive events. By this
// point AppKit has finished applicationDidFinishLaunching, so it's safe to
// install the status item and request notification permission.
func (a *App) onRuntimeReady() {
	a.nativeOnce.Do(func() {
		// Switch to accessory activation policy *before* the first break
		// fires. Without this, macOS treats Ruhzeit as a regular app and
		// refuses to render its windows on top of fullscreen-app Spaces.
		// As a side effect, this also removes the Dock icon — Ruhzeit is
		// menu-bar-driven anyway. Users who opted into ShowInDock keep
		// the regular policy (Dock icon) at the cost of that capability.
		if a.cfg.Get().General.ShowInDock {
			platform.SetRegularActivationPolicy()
		} else {
			platform.SetAccessoryActivationPolicy()
		}
		a.setupStatusBar()
		a.setupNotifications()
		a.setupOverlayHandlers()
	})
	a.emit("scheduler:hydrate", a.snapshotPayload())
}

// ServiceShutdown is invoked when the app quits.
func (a *App) ServiceShutdown() error {
	if a.cancelCtx != nil {
		a.cancelCtx()
	}
	a.sched.Stop()
	if a.stats != nil {
		// No more sink calls once the actor has stopped; flush queued
		// events before closing the store.
		close(a.statsQueue)
		a.statsWG.Wait()
		_ = a.stats.Close()
	}
	if sb := a.getStatus(); sb != nil {
		sb.Teardown()
	}
	if a.busy != nil {
		a.busy.Close()
	}
	platform.CloseOverlays()
	platform.CloseNotifications(context.Background())
	a.cfg.Close()
	return nil
}

// ---------- Bound methods (JS → Go) ----------

// GetConfig returns the current configuration.
func (a *App) GetConfig() config.Config { return a.cfg.Get() }

// SaveConfig validates and persists a new configuration. Returns the
// (possibly clamped) config that was saved.
func (a *App) SaveConfig(c config.Config) (config.Config, error) {
	prev := a.cfg.Get()
	saved, err := a.cfg.Set(c)
	if err != nil {
		slog.Error("save config", "err", err)
		return saved, err
	}
	if saved.General.StartAtLogin != prev.General.StartAtLogin {
		if ok := platform.SetLoginItemEnabled(saved.General.StartAtLogin); !ok {
			slog.Warn("login item change failed", "enabled", saved.General.StartAtLogin)
		}
	}
	if saved.General.ShowInDock != prev.General.ShowInDock {
		if saved.General.ShowInDock {
			platform.SetRegularActivationPolicy()
		} else {
			platform.SetAccessoryActivationPolicy()
		}
	}
	a.emit("config:updated", saved)
	return saved, nil
}

// GetSnapshot returns the scheduler's current state, enriched with the info
// needed to render a break that is already underway when the frontend
// attaches (e.g. the app reloads mid-break).
func (a *App) GetSnapshot() SnapshotPayload { return a.snapshotPayload() }

// GetStatsHistory returns persisted daily aggregates for the last `days`
// local calendar days, oldest first, zero-filled for quiet days. Any stats
// events queued by the scheduler are flushed first so the caller sees the
// effect of breaks that just fired.
func (a *App) GetStatsHistory(days int) []stats.Day {
	if a.stats == nil {
		return nil
	}
	if a.statsFlush != nil && a.ctx != nil {
		done := make(chan struct{})
		select {
		case a.statsFlush <- done:
			select {
			case <-done:
			case <-a.ctx.Done():
			}
		case <-a.ctx.Done():
		}
	}
	return a.stats.History(days)
}

// SnapshotPayload is a scheduler.Snapshot plus the in-progress break details
// the scheduler itself doesn't carry. Fields of the embedded Snapshot are
// serialized flat, so JS consumers can treat it exactly like a Snapshot.
type SnapshotPayload struct {
	scheduler.Snapshot
	DurationSeconds int      `json:"durationSeconds,omitempty"`
	Tip             tips.Tip `json:"tip,omitempty"`
	BreakKind       string   `json:"breakKind,omitempty"`
}

// snapshotPayload builds the enriched snapshot for the frontend.
func (a *App) snapshotPayload() SnapshotPayload {
	snap := a.sched.Snapshot()
	p := SnapshotPayload{Snapshot: snap}
	if snap.Phase == scheduler.PhaseOnBreak {
		a.mu.RLock()
		p.DurationSeconds = int(a.currentBreakDur.Seconds())
		p.Tip = a.currentTip
		a.mu.RUnlock()
		p.BreakKind = string(snap.CurrentKind)
	}
	return p
}

// GetTips returns all known exercise tips.
func (a *App) GetTips() []tips.Tip { return a.tips.All() }

// IsFirstLaunch reports whether the configuration file existed at startup.
func (a *App) IsFirstLaunch() bool { return !a.cfg.Exists() }

// MarkFirstLaunchComplete persists the (possibly default) config so future
// launches know first-run is done.
func (a *App) MarkFirstLaunchComplete() error {
	_, err := a.cfg.Set(a.cfg.Get())
	return err
}

// TakeBreakNow triggers an immediate break.
func (a *App) TakeBreakNow() { a.sched.TakeBreakNow() }

// EndBreak ends the current break.
func (a *App) EndBreak() { a.sched.EndBreak() }

// SkipBreak skips the current break.
func (a *App) SkipBreak() {
	a.sched.SkipBreak()
}

// PostponeBreak postpones the current or upcoming break using the configured
// postpone duration.
func (a *App) PostponeBreak() { a.sched.PostponeBreak() }

// SnoozeBreak postpones the current or upcoming break for the given number of
// minutes. Values are clamped to a sane 1..120 minute range.
func (a *App) SnoozeBreak(minutes int) {
	if minutes < 1 {
		minutes = 1
	} else if minutes > 120 {
		minutes = 120
	}
	a.sched.PostponeBreakFor(time.Duration(minutes) * time.Minute)
}

// PauseBreaks pauses the schedule.
func (a *App) PauseBreaks() { a.sched.Pause() }

// ResumeBreaks resumes the schedule.
func (a *App) ResumeBreaks() { a.sched.Resume() }

// ResetBreaks resets the schedule.
func (a *App) ResetBreaks() { a.sched.Reset() }

// GetVersion returns the built-in application version.
func (a *App) GetVersion() string { return version.Version }

// GetDetectionHealth returns per-signal busy-detection status from the most
// recent sample. Platforms without busy detection return an empty result,
// and the preferences UI hides the panel via capability flags.
func (a *App) GetDetectionHealth() platform.DetectionHealth {
	if a.busy == nil {
		return platform.DetectionHealth{}
	}
	return a.busy.DetectionHealth()
}

// RefreshDetection forces a fresh detection sample (the preferences "Test
// detection" action) and returns the updated per-signal status.
func (a *App) RefreshDetection() platform.DetectionHealth {
	if a.busy == nil {
		return platform.DetectionHealth{}
	}
	return a.busy.RefreshDetection()
}

// GetCapabilities reports what the host platform supports. The preferences UI
// uses it to hide controls that would be no-ops — without this, Windows and
// Linux users see "Show in Dock" and "Show countdown in menu bar" switches
// that silently do nothing.
func (a *App) GetCapabilities() platform.Capabilities { return platform.Caps }

// GetSystemLanguage returns the OS preferred language ("en" or "de") so the
// preferences UI can show what "System default" resolves to.
func (a *App) GetSystemLanguage() string { return platform.SystemLanguage() }

// resolveLanguage returns the effective UI language for the current config.
func (a *App) resolveLanguage() string {
	return i18n.Resolve(a.cfg.Get().General.Language, platform.SystemLanguage())
}

func (a *App) language() string { return a.resolveLanguage() }

func (a *App) tr(key string) string { return i18n.T(a.language(), key) }

// CheckForUpdates queries GitHub releases for a newer version. It only runs
// when the user clicks the update button — never automatically — so Ruhzeit
// stays network-silent otherwise.
func (a *App) CheckForUpdates() update.Info {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return update.Check(ctx)
}

// ShowMainWindow brings the main window into the foreground.
func (a *App) ShowMainWindow() { a.showWindow() }

// FocusExisting surfaces the running instance's window in response to a
// second launch. Unminimising first matters when the window is minimized:
// WindowShow alone is a no-op for a minimized window, so the second launch
// would exit without bringing Ruhzeit into view.
func (a *App) FocusExisting() {
	if a.ctx == nil {
		return
	}
	if w := a.getWindow(); w != nil {
		w.UnMinimise()
		w.Show()
	}
}

// QuitApp exits the application.
func (a *App) QuitApp() {
	if app := a.getWailsApp(); app != nil {
		app.Quit()
	}
}

// OpenPreferences shows the main window and emits the open-preferences UI
// event. Used by the macOS top-bar menu.
func (a *App) OpenPreferences() {
	a.showWindow()
	a.emit("ui:open-preferences")
}

// ---------- Internal: status bar ----------

func (a *App) setStatus(sb platform.StatusBar) {
	a.mu.Lock()
	a.status = sb
	a.mu.Unlock()
}

func (a *App) getStatus() platform.StatusBar {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.status
}

func (a *App) setupStatusBar() {
	// Use a native vector template icon. This avoids raster/template
	// rendering glitches (the old gray-square issue) and lets us reflect
	// running/paused/busy/break states directly in the menu bar.
	sb := platform.SetupStatusBar("")
	a.setStatus(sb)
	sb.SetBuiltinIcon(platform.StatusIconRunning)

	sb.AddDisabled(tagNextBreak, a.tr("status.loading"))
	sb.AddSeparator()
	sb.AddItem(tagTakeBreak, a.tr("menu.takeBreak"), a.sched.TakeBreakNow)
	sb.AddSeparator()
	sb.AddItem(tagPause, a.tr("menu.pause"), a.sched.Pause)
	sb.AddItem(tagResume, a.tr("menu.resume"), a.sched.Resume)
	sb.SetItemHidden(tagResume, true)
	sb.AddItem(tagReset, a.tr("menu.reset"), a.sched.Reset)
	sb.AddSeparator()
	sb.AddItem(tagShow, a.tr("menu.show"), func() {
		a.showWindow()
	})
	sb.AddItem(tagPrefs, a.tr("menu.preferences"), func() {
		a.OpenPreferences()
	})
	sb.AddSeparator()
	sb.AddItem(tagQuit, a.tr("menu.quit"), func() { a.QuitApp() })
	a.lastMenuLang = a.language()
}

// refreshStatusBarMenu re-labels static menu items after a language change.
func (a *App) refreshStatusBarMenu(sb platform.StatusBar, lang string) {
	if sb == nil {
		return
	}
	sb.UpdateItem(tagTakeBreak, i18n.T(lang, "menu.takeBreak"))
	sb.UpdateItem(tagPause, i18n.T(lang, "menu.pause"))
	sb.UpdateItem(tagResume, i18n.T(lang, "menu.resume"))
	sb.UpdateItem(tagReset, i18n.T(lang, "menu.reset"))
	sb.UpdateItem(tagShow, i18n.T(lang, "menu.show"))
	sb.UpdateItem(tagPrefs, i18n.T(lang, "menu.preferences"))
	sb.UpdateItem(tagQuit, i18n.T(lang, "menu.quit"))
}

func (a *App) updateStatusBar(snap scheduler.Snapshot) {
	status := a.getStatus()
	if status == nil {
		return
	}
	cfg := a.cfg.Get()
	lang := a.resolveLanguage()
	if a.lastMenuLang != "" && a.lastMenuLang != lang {
		a.refreshStatusBarMenu(status, lang)
		a.lastMenuLang = lang
	}
	title := "" // menu-bar countdown text (only while scheduled)

	switch snap.Phase {
	case scheduler.PhasePaused:
		status.SetBuiltinIcon(platform.StatusIconPaused)
		status.UpdateItem(tagNextBreak, i18n.T(lang, "status.pausedManual"))
		status.SetItemHidden(tagPause, true)
		status.SetItemHidden(tagResume, false)
	case scheduler.PhaseAutoPaused:
		detail := a.pauseDetail(snap)
		if snap.PauseReason == scheduler.PauseReasonIdle || detail == i18n.T(lang, "busy.away") || snap.AutoPauseReason == "away" {
			// Idle-away gets its own icon and wording so users can tell
			// "you walked away" apart from "meeting / media playing".
			// Media playback always reports as busy, never as away.
			status.SetBuiltinIcon(platform.StatusIconPaused)
			status.UpdateItem(tagNextBreak, i18n.T(lang, "status.awayPaused"))
		} else {
			status.SetBuiltinIcon(platform.StatusIconBusy)
			// Auto-paused (busy detection). Show why so the user doesn't
			// wonder why their break didn't fire.
			status.UpdateItem(tagNextBreak, i18n.Tf(lang, "status.pausedDetail", map[string]string{"detail": detail}))
		}
		// Allow manual pause/resume even while auto-paused; manual pause
		// takes precedence and survives busy-clear.
		status.SetItemHidden(tagPause, false)
		status.SetItemHidden(tagResume, true)
	case scheduler.PhaseOnBreak:
		status.SetBuiltinIcon(platform.StatusIconBreak)
		status.UpdateItem(tagNextBreak, i18n.T(lang, "status.breakProgress"))
		status.SetItemHidden(tagPause, false)
		status.SetItemHidden(tagResume, true)
	default:
		status.SetBuiltinIcon(platform.StatusIconRunning)
		left := time.Until(snap.NextBreakAt)
		if left < 0 {
			left = 0
		}
		kindKey := "kind.short"
		if snap.NextKind == scheduler.BreakLong {
			kindKey = "kind.long"
		}
		status.UpdateItem(tagNextBreak, i18n.Tf(lang, "status.breakIn", map[string]string{
			"kind": i18n.T(lang, kindKey),
			"time": formatCountdown(left),
		}))
		status.SetItemHidden(tagPause, false)
		status.SetItemHidden(tagResume, true)
		if cfg.General.StatusBarTitle {
			title = formatCountdown(left)
		}
	}

	// Only touch the title when it actually changed; this runs every second.
	if title != a.lastBarTitle {
		status.SetTitle(title)
		a.lastBarTitle = title
	}
}

// pauseDetail returns the localized auto-pause label: the busy source's
// label when present (localized if it matches a known signal), otherwise a
// fallback derived from the typed PauseReason.
func (a *App) pauseDetail(snap scheduler.Snapshot) string {
	lang := a.language()
	if snap.AutoPauseReason != "" {
		return localizeBusyDetail(lang, snap.AutoPauseReason)
	}
	switch snap.PauseReason {
	case scheduler.PauseReasonMicrophone:
		return i18n.T(lang, "busy.inMeeting")
	case scheduler.PauseReasonMedia:
		return i18n.T(lang, "busy.media")
	case scheduler.PauseReasonMicrophoneAndMedia:
		return i18n.T(lang, "busy.micMedia")
	case scheduler.PauseReasonIdle:
		return i18n.T(lang, "busy.away")
	case scheduler.PauseReasonManual:
		return i18n.T(lang, "menu.pause")
	default:
		return i18n.T(lang, "busy.busy")
	}
}

func localizeBusyDetail(lang, label string) string {
	switch label {
	case "in a meeting":
		return i18n.T(lang, "busy.inMeeting")
	case "media playing":
		return i18n.T(lang, "busy.media")
	case "in call · media":
		return i18n.T(lang, "busy.micMedia")
	case "away":
		return i18n.T(lang, "busy.away")
	case "busy":
		return i18n.T(lang, "busy.busy")
	default:
		return label
	}
}

// ---------- Internal: notifications ----------

func (a *App) setupNotifications() {
	platform.SetNotificationHandler(func(action platform.NotifAction) {
		switch action {
		case platform.NotifSkip:
			a.sched.SkipBreak()
		case platform.NotifPostpone:
			a.sched.PostponeBreak()
		case platform.NotifDefault:
			a.sched.TakeBreakNow()
		}
	})
}

// setupOverlayHandlers wires button clicks inside the native overlay
// (Skip / Postpone) into the scheduler.
func (a *App) setupOverlayHandlers() {
	platform.SetOverlayActionHandler(func(action platform.OverlayAction) {
		switch action {
		case platform.OverlaySkip:
			a.sched.SkipBreak()
		case platform.OverlayPostpone:
			a.sched.PostponeBreak()
		case platform.OverlaySnooze5:
			a.sched.PostponeBreakFor(5 * time.Minute)
		case platform.OverlaySnooze15:
			a.sched.PostponeBreakFor(15 * time.Minute)
		}
	})
}

// ---------- Internal: event pump ----------

// eventPump translates scheduler events into Wails events for the UI and
// orchestrates native overlay/notification side effects. It also runs a
// 1-second status-bar refresh so the menu-bar countdown stays current.
func (a *App) eventPump(ctx context.Context) {
	statusTicker := time.NewTicker(time.Second)
	defer statusTicker.Stop()

	previousApp := ""

	for {
		select {
		case <-ctx.Done():
			return

		case <-statusTicker.C:
			a.updateStatusBar(a.sched.Snapshot())

		case ev, ok := <-a.sched.Events():
			if !ok {
				return
			}
			a.handleSchedulerEvent(ev, &previousApp)
		}
	}
}

func (a *App) handleSchedulerEvent(ev scheduler.Event, previousApp *string) {
	cfg := a.cfg.Get()
	lang := a.language()

	switch ev.Kind {
	case scheduler.EventNotify:
		// Capture the frontmost app NOW, before the user can interact with
		// the notification (which would change focus). If we wait until
		// EventBreakStart we may have already activated Ruhzeit and lose the
		// real previous-app context, especially when the previous app was
		// in a fullscreen Space.
		if name := platform.FrontmostApp(); name != "" {
			*previousApp = name
			slog.Info("captured previous app", "name", name)
		}
		if cfg.Notification.Enabled {
			labelKey := "kind.shortLower"
			if ev.BreakKind == scheduler.BreakLong {
				labelKey = "kind.longLower"
			}
			platform.Notify(
				a.ctx,
				i18n.Tf(lang, "notify.title", map[string]string{"kind": i18n.T(lang, labelKey)}),
				i18n.Tf(lang, "notify.body", map[string]string{"seconds": fmt.Sprintf("%d", ev.SecondsUntil)}),
				cfg.Notification.ShowActions,
				cfg.Notification.PlaySound,
			)
		}

	case scheduler.EventBreakStart:
		// Last chance to capture the previous app, in case there was no
		// pre-break notification (warning disabled, or user invoked
		// "Take a break now" directly).
		if *previousApp == "" {
			if name := platform.FrontmostApp(); name != "" {
				*previousApp = name
				slog.Info("captured previous app at break start", "name", name)
			}
		}

		tip := a.localizeTip(lang, a.pickTip(ev.BreakKind))
		dur := time.Until(ev.Snapshot.BreakEndsAt)
		if dur < 0 {
			dur = 0
		}
		a.mu.Lock()
		a.currentBreakDur = dur
		a.currentTip = tip
		a.mu.Unlock()

		// Render the break as native NSPanel overlays on EVERY screen.
		// We deliberately do NOT show the Wails main window — standard
		// NSWindows can't appear on fullscreen-app Spaces, but our panels
		// can. This way every monitor gets the same UI regardless of
		// which Space the user is on.
		title := i18n.T(lang, "kind.shortBreak")
		kindStr := "short"
		if ev.BreakKind == scheduler.BreakLong {
			title = i18n.T(lang, "kind.longBreak")
			kindStr = "long"
		}
		slog.Info("break started",
			"kind", ev.BreakKind,
			"screenCount", platform.ScreenCount(),
			"allMonitors", cfg.Display.AllMonitors,
			"fullscreen", cfg.Display.Fullscreen)

		// Platforms without native panels (Windows/Linux) use the Wails
		// window as the break surface. Showing it is mandatory there —
		// otherwise the user gets the notification and then simply nothing.
		if !platform.Caps.NativeOverlays {
			a.showWindow()
			if cfg.Display.Fullscreen {
				if w := a.getWindow(); w != nil {
					w.Fullscreen()
				}
			}
		}

		platform.CreateOverlays(platform.OverlayOptions{
			Kind:              kindStr,
			Title:             title,
			Timer:             formatTimer(int(dur.Seconds())),
			Tip:               tip.Text,
			HexAccent:         cfg.Display.AccentColor,
			RemainingLabel:    i18n.T(lang, "overlay.remaining"),
			BreatheLabel:      i18n.T(lang, "overlay.breathe"),
			SkipLabel:         i18n.T(lang, "overlay.skip"),
			PostponeLabel:     i18n.T(lang, "overlay.postpone"),
			Snooze5Label:      "+5m",
			Snooze15Label:     "+15m",
			ShowActions:       true,
			Fullscreen:        cfg.Display.Fullscreen,
			CurrentScreenOnly: !cfg.Display.AllMonitors,
		})

	case scheduler.EventBreakTick:
		platform.UpdateOverlayTimer(formatTimer(ev.SecondsLeft))

	case scheduler.EventBreakEnd, scheduler.EventSkipped:
		// Close every overlay and return focus to the previous app.
		platform.CloseOverlays()
		if !platform.Caps.NativeOverlays {
			// Mirror the fullscreen entered at break start so the
			// dashboard comes back as a normal window.
			if w := a.getWindow(); w != nil {
				w.UnFullscreen()
			}
		}

		prev := *previousApp
		*previousApp = ""
		slog.Info("break ended, restoring previous app", "name", prev)
		platform.HideSelfAndActivate(prev)

	case scheduler.EventNatural:
		// A natural break is credited from idle time: no overlay was ever
		// shown and no previous app is needed. Drop any app captured at the
		// pre-break warning so a later break can't restore a stale one, and
		// do NOT hide Ruhzeit (that would make the dashboard vanish).
		*previousApp = ""

	case scheduler.EventReset:
		// Reset can interrupt an on-screen break; dismiss overlays. Only
		// restore focus when a break was actually active — the scheduler
		// sets BreakKind on EventReset only then, so a reset during the
		// warning window won't hide the dashboard.
		platform.CloseOverlays()
		if !platform.Caps.NativeOverlays {
			if w := a.getWindow(); w != nil {
				w.UnFullscreen()
			}
		}
		prev := *previousApp
		*previousApp = ""
		if ev.BreakKind != "" && prev != "" {
			slog.Info("schedule reset, restoring previous app", "name", prev)
			platform.HideSelfAndActivate(prev)
		}
	}

	// Always emit a typed event for the frontend.
	a.emit("scheduler:event", a.frontendEvent(ev))
	a.updateStatusBar(ev.Snapshot)
}

// frontendEvent enriches the scheduler event with anything the UI needs but
// the scheduler doesn't carry (tips, durations).
func (a *App) frontendEvent(ev scheduler.Event) map[string]interface{} {
	out := map[string]interface{}{
		"kind":         string(ev.Kind),
		"snapshot":     ev.Snapshot,
		"breakKind":    string(ev.BreakKind),
		"secondsLeft":  ev.SecondsLeft,
		"secondsUntil": ev.SecondsUntil,
	}
	a.mu.RLock()
	if ev.Kind == scheduler.EventBreakStart {
		out["tip"] = a.currentTip
		out["durationSeconds"] = int(a.currentBreakDur.Seconds())
	}
	a.mu.RUnlock()
	return out
}

func (a *App) pickTip(kind scheduler.BreakKind) tips.Tip {
	if kind == scheduler.BreakLong {
		return a.tips.PickForLong()
	}
	return a.tips.PickForShort()
}

// localizeTip replaces a built-in tip's English text with the current
// language's translation when a translation exists. Custom tips (IDs outside
// the built-in catalog) are returned unchanged.
func (a *App) localizeTip(lang string, tip tips.Tip) tips.Tip {
	if tip.ID == 0 {
		tip.Text = i18n.T(lang, "tip.fallback")
		return tip
	}
	key := fmt.Sprintf("tip.%d", tip.ID)
	if translated := i18n.T(lang, key); translated != key {
		tip.Text = translated
	}
	return tip
}

func formatTimer(secs int) string {
	if secs < 0 {
		secs = 0
	}
	m := secs / 60
	s := secs % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}

// formatCountdown renders a time-until-break for the menu bar. Waits over an
// hour (e.g. deferred to the next working window) render as "16h05m".
// Negative durations clamp to zero.
func formatCountdown(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
