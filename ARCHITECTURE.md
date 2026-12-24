# Ruhzeit — Architecture

This document describes the rebuilt Ruhzeit codebase. Keep it in sync with
the code; if you find a discrepancy, the code wins.

## Goals

1. **Correctness over cleverness.** Bugs in a break reminder are silent —
   the user just stops getting reminders. The state machine and tests are
   the most important code in the repo.
2. **One source of truth.** Time, configuration, and break state each have
   exactly one owner.
3. **Native macOS, properly.** Native AppKit /
   `UNUserNotificationCenter` / IOKit for the core behavior. The only
   shell-out is a conservative, 500 ms-timeout `osascript` URL lookup for the
   frontmost browser used by busy detection — it runs on a background
   goroutine, never the scheduler actor.
4. **Frontend renders, doesn't compute.** The Vue side never owns the break
   countdown — it just displays the value the backend ticks every second.

## Layout

```
ruhzeit/
├── main.go                          # ~140 LOC entrypoint
├── internal/
│   ├── log/      logger.go          # slog → ~/Library/Logs/Ruhzeit/ruhzeit.log
│   ├── clock/    clock.go           # Clock interface + System + FakeClock
│   ├── config/   config.go          # typed nested config
│   │             duration.go        # Duration JSON marshalling
│   │             store.go           # atomic load/save + pub/sub
│   ├── tips/     tips.go            # exercise-tip catalog
│   ├── i18n/     i18n.go            # backend message catalogs (en, de)
│   ├── platform/ platform.go        # OS seam: contracts + capability flags
│   │             platform_darwin.go # darwin impl -> internal/macos
│   │             platform_other.go  # Windows/Linux lite: notifications, no-ops
│   ├── scheduler/state.go           # FSM types
│   │             scheduler.go       # actor goroutine
│   │             scheduler_test.go  # 43 tests w/ FakeClock
│   ├── macos/    bridge.h           # shared C declarations
│   │             bridge.m           # AppKit / UN / IOKit
│   │             cgo_darwin.go      # cgo flags
│   │             {statusbar,
│   │              notifications,
│   │              workspace,
│   │              idle,
│   │              busy,
│   │              windows}_darwin.go
│   │             stubs_other.go     # no-op stubs for !darwin
│   └── breakapp/ app.go             # Wails-bound facade
└── frontend/src/
    ├── main.js
    ├── App.vue                      # router (welcome | break | dashboard)
    ├── style.css
    ├── lib/
    │   ├── api.js                   # typed Wails RPC wrapper
    │   ├── store.js                 # reactive() store + actions
    │   └── duration.js              # Go duration ↔ {value, unit}
    ├── composables/
    │   ├── useCountdown.js          # rAF-based countdown
    │   └── useShortcuts.js          # keyboard shortcuts
    ├── views/
    │   ├── DashboardView.vue
    │   ├── BreakView.vue
    │   ├── PreferencesView.vue
    │   └── WelcomeView.vue
    └── components/
        ├── BreakCountdown.vue
        ├── BreathingGuide.vue
        ├── ExerciseTip.vue
        ├── LongBreakProgress.vue
        ├── StatsRow.vue
        └── preferences/Section{Schedule,Notifications,Display,
                                WorkingHours,Idle,General}.vue
```

## Concurrency Model

The scheduler is the only place mutable state lives, and it's owned by a
single goroutine. The "actor pattern" makes mutexes unnecessary:

```
                 ┌─────────────────────────────────────────┐
                 │           scheduler.run()               │
                 │  for {                                  │
                 │      select {                           │
                 │      case <-ctx.Done(): return          │
                 │      case cfg := <-cfgCh: …             │
                 │      case cmd := <-cmds: cmd.apply(…)   │
                 │      case <-breakTimer.C: …             │
                 │      case <-notifyTimer.C: …            │
                 │      case <-tickTimer.C: …              │
                 │      case <-busyTimer.C: …              │
                 │      }                                  │
                 │  }                                      │
                 └─────────────────────────────────────────┘
                                ▲              │
                       commands │              │ events
                                │              ▼
        ┌──────────────────────┴───────┐  ┌──────────────────┐
        │ breakapp.App methods (Wails) │  │ breakapp.eventPump│
        │ - TakeBreakNow → cmds <-     │  │  reads events,    │
        │ - SaveConfig   → cfgCh <-    │  │  emits Wails ev,  │
        │ - PauseBreaks  → cmds <-     │  │  drives macOS     │
        └──────────────────────────────┘  └──────────────────┘
```

Anything that wants to mutate state sends a `command` over `s.cmds`. Timers
fire as channel reads on the same select. There are no mutexes inside the
actor.

External observers get a snapshot via `s.Snapshot()` (synchronous round-trip
through a response channel) or subscribe to `s.Events()`.

## State Machine

```
                ┌─────────────┐
       Start →  │   Idle      │ ←─────────────────────────┐
                └──────┬──────┘                            │
                       │ scheduleNext                      │
                       ▼                                   │
                ┌─────────────┐    Pause    ┌──────────┐   │
                │ Scheduled   │ ──────────→ │ Paused   │   │
                └──────┬──────┘ ←────Resume └──────────┘   │
                       │ T - notifyWarn                    │
                       ▼                                   │
                ┌─────────────┐                            │
                │ Notifying   │                            │
                └──────┬──────┘                            │
                       │ T - 0                             │
                       │  (or cmdTakeBreak from any state) │
                       ▼                                   │
                ┌─────────────┐                            │
                │ OnBreak     │ ── Skip / Postpone ────────┘
                └──────┬──────┘
                       │ duration elapsed (or cmdEndBreak)
                       └──────────────────────────────────→ Idle
```

`shortsCompleted` increments after every short. When it reaches
`config.LongEvery`, the *next* break becomes a long break (then the counter
resets when the long break ends). Bug-for-bug compatibility with the old
implementation is *not* preserved here — the previous code scheduled long
breaks at `interval × count` minutes; the new code correctly schedules them
at `interval` minutes after the threshold short break.

## Key design choices

### `Clock` interface
Production uses `clock.System`; tests use `clock.FakeClock` whose `Advance`
method drives virtual time deterministically. Every timer the scheduler
creates goes through this interface. Result: 43 scheduler tests run in
~1.5s with no `time.Sleep`s.

### Config: structured + validated
`config.Config` is a tree of small structs (`ScheduleConfig`,
`NotificationConfig`, …). `Validate()` clamps every numeric field to a sane
range before persistence. Durations marshal as Go duration strings ("10m",
"20s") so the file is hand-editable. Atomic write (`*.tmp` then `rename`)
guarantees the file is never half-written.

Runtime state (`is the user paused right now?`) lives only in scheduler
memory, not in the config file. A crash mid-break can't strand the user in
a paused state.

### Native macOS bridge (almost no AppleScript)
- **Status bar**: `NSStatusItem` with menu items whose target is a Go
  callback exported via `//export ruhzeitStatusBarClicked`. No polling.
- **Notifications**: `UNUserNotificationCenter` with action buttons (Skip /
  Postpone). User taps go through `//export ruhzeitNotificationAction`
  straight into the scheduler.
- **Frontmost app / activation**: `NSWorkspace`. Returns bundle IDs (more
  reliable than localized names) and uses
  `activateWithOptions:NSApplicationActivateIgnoringOtherApps`.
- **Idle**: `CGEventSourceSecondsSinceLastEventType` (no polling required;
  IOKit caches it).
- **Busy detection**: microphone (`CoreAudio`) and Now Playing (MediaRemote),
  plus — only when a supported browser is frontmost — a 500 ms-timeout
  `osascript` URL lookup. A background sampler goroutine refreshes a cached
  reading every 2 s; `BusyState()` is a cheap getter so the scheduler actor
  never blocks on IOKit or `osascript`.
- **Multi-monitor overlays**: borderless `NSWindow` per non-primary
  `NSScreen` with a CAGradient background. The Wails main window handles the
  primary screen; overlays handle the rest.

All AppKit calls dispatch onto the main queue inside `bridge.m`, so Go
callers can safely invoke them from any goroutine.

### Frontend: backend-driven
- The store (`lib/store.js`) is a `reactive()` Vue object. There's no Pinia,
  no Vuex — just `import { state, api } from './lib/store'`.
- The break countdown is driven by `EventBreakTick` events from the
  scheduler. Vue *never* runs its own setInterval for the break — only the
  next-break-in display uses a `useCountdown` composable, and that
  recomputes from wall-clock every animation frame so it survives sleep.
- Components are small (BreakCountdown, BreathingGuide, ExerciseTip, …) and
  pure — they take props and emit events.

### Cross-platform seam
`internal/platform` is the only place the portable core meets the OS. It
declares the `StatusBar`, `BusySource`, and `IdleSource` contracts and the
shared enums; `platform_darwin.go` delegates to `internal/macos` (with a small
adapter for the bridge's own `MenuTag`/`StatusIconState` types) and
`platform_other.go` implements the Windows/Linux lite edition. `breakapp` and
`main` depend only on `platform`, so platform work never touches the scheduler
or UI.

One `platform.Capabilities` struct describes what an implementation can
actually do. `breakapp` reads it to pick a fallback behaviour, and the
preferences UI reads it — through the bound `GetCapabilities` — to hide
controls that would otherwise be silent no-ops:

| Flag | false means |
|---|---|
| `NativeOverlays` | `CreateOverlays` is a no-op; `breakapp` shows the Wails window (fullscreened if asked) so the break is visible at all |
| `SystemTray` | no tray to restore from, so `main` keeps `HideWindowOnClose: false` — otherwise closing strands an invisible process |
| `DockIcon` | no dock/accessory activation-policy switch, so "Show in Dock" is hidden |
| `LoginItem` | launch-at-login can't be toggled, so "Start at login" is hidden |
| `BusyDetection` | meetings and media can't be observed, so the busy toggles are hidden |
| `IdleDetection` | idle time isn't observable, so "Pause when idle" and natural breaks are hidden |

macOS sets all six in `platform_darwin.go`'s `init()`, and
`platform_darwin_test.go` pins that: advertising a capability macOS can't
honour would hide a setting users can actually use.

Windows/Linux therefore get: the same scheduler, config, dashboard, preferences
and break screen; system notifications through the Wails notification service
(D-Bus on Linux, WinRT/toast on Windows); and no tray, busy detection, idle
detection, native overlays or launch-at-login. `Notify` ignores the
action-button and sound flags there, since notification actions are
macOS-only.

Every macOS bridge file has a `//go:build darwin` tag and a sibling
`stubs_other.go` with `//go:build !darwin`. `GOOS=linux CGO_ENABLED=0` and
`GOOS=windows CGO_ENABLED=0` builds keep CI fast and stop darwin-specific
imports from leaking outside `internal/macos`; the `Package` CI job then does a
real cgo `wails3 build` on both platforms, which is the check that matters for
GTK/WebKit and the Windows toolchain.

## Testing

```
go test -race ./internal/... .   # 56 tests, ~2s
go vet ./internal/... .          # zero issues
GOOS=linux CGO_ENABLED=0 go build -tags purego ./internal/... .  # cross-compile sanity
GOOS=windows CGO_ENABLED=0 go build ./internal/... .             # cross-compile sanity
npm --prefix frontend run lint            # frontend ESLint (flat/essential)
npm --prefix frontend run build           # frontend bundle (vite build)
```

Coverage by package:
- `internal/clock` — 4 tests covering fake-clock semantics
- `internal/config` — 9 tests: defaults, validation, atomic store, pub/sub,
  working-hours predicate
- `internal/scheduler` — 43 tests: every transition, postpone, pause,
  natural breaks, working-hours deferral, config changes mid-flight

The scheduler tests are the most valuable test suite in the project — they
exercise every state transition without ever calling `time.Sleep`. If a
future change breaks the long-break math again, a test fires immediately.

## Adding features

Common changes:

| Change | Where | Roughly |
|--------|-------|---------|
| New config setting | `internal/config/config.go` + a section component | 10–20 LOC |
| New scheduler behavior | new test in `scheduler_test.go`, new transition | 30–50 LOC |
| New macOS integration | new `*_darwin.go` + bridge function in `.h`/`.m` | 40–80 LOC |
| New view | `frontend/src/views/*.vue`, route from `App.vue` | 50–100 LOC |
| New status-bar menu item | a `tag*` const + `sb.AddItem()` call in `breakapp.app.go` | 5 LOC |

## What's not in scope (yet)

- **Cursor-following countdown** (à la DeskRest) — needs a tiny transparent
  always-on-top NSWindow tracked to the cursor; would live in `macos`.
- **Focus/Do Not Disturb integration** — there's no public macOS API for
  this; possible workarounds use private symbols or scriptableness.
- **Statistics persistence** — currently in-memory only. Would add a
  `internal/stats` package that writes ndjson to
  `~/Library/Application Support/Ruhzeit/stats.log`.
- **Custom exercises UI** — the `tips.Catalog` already supports `Add` /
  `Remove`; just need a frontend section.
- **Windows/Linux tray and busy detection** — the lite build ships without
  them. A tray needs a real `StatusBar` implementation: a systray library on
  Windows, and on Linux a sidecar process, because a second GTK main loop
  conflicts with the one Wails owns.
