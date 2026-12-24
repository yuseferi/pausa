<p align="center">
  <img src="screenshots/banner.png" alt="Ruhzeit — break reminders that know when you're busy" width="100%">
</p>

<h1 align="center">Ruhzeit</h1>

<p align="center">
  <strong>Break reminders that stay out of your way during meetings — and take over the whole screen when it's time to rest.</strong>
</p>

<p align="center">
  <strong>Private by design:</strong> no account, no telemetry, no analytics, no crash reporting,
  and no automatic network requests — <strong>your data never leaves your Mac</strong>.
  <a href="PRIVACY.md">Read the privacy policy</a>.
</p>

<p align="center">
  <a href="https://github.com/yuseferi/ruhzeit/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/yuseferi/ruhzeit?color=0ea5e9&label=release"></a>
  <a href="https://github.com/yuseferi/ruhzeit/blob/main/LICENSE"><img alt="License: MIT" src="https://img.shields.io/github/license/yuseferi/ruhzeit?color=0ea5e9"></a>
  <img alt="Privacy: no telemetry, local-only" src="https://img.shields.io/badge/privacy-no%20telemetry%20%C2%B7%20local--only-0f766e">
  <img alt="Platform: macOS, Windows, Linux" src="https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-111111?logo=apple&logoColor=white">
  <a href="https://github.com/yuseferi/ruhzeit/actions/workflows/ci.yml"><img alt="CI status" src="https://github.com/yuseferi/ruhzeit/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/yuseferi/ruhzeit/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/yuseferi/ruhzeit?style=social"></a>
</p>

<p align="center">
  Native macOS menu-bar app · Built with Go, Wails, AppKit &amp; Vue · No account, no telemetry, no data collection — everything stays local
</p>

<p align="center">
  <a href="https://yuseferi.github.io/ruhzeit/">Website</a> &middot;
  <a href="https://yuseferi.github.io/ruhzeit/#demo">30-second demo</a> &middot;
  <a href="#install">Install</a> &middot;
  <a href="#why-ruhzeit">Why Ruhzeit</a> &middot;
  <a href="#screenshots">Screenshots</a> &middot;
  <a href="#features">Features</a> &middot;
  <a href="#busy-detection-in-detail">Busy detection</a> &middot;
  <a href="PRIVACY.md">Privacy</a> &middot;
  <a href="#configuration">Configuration</a> &middot;
  <a href="#development">Development</a>
</p>

<p align="center">
  <img src="screenshots/break-overlay.png" alt="Ruhzeit fullscreen break overlay with the countdown, a break tip, Postpone, +5m/+15m snooze, and Skip actions" width="820">
</p>

## Install

Homebrew is the recommended path:

```bash
brew install --cask yuseferi/ruhzeit/ruhzeit
```

This automatically taps
[`yuseferi/homebrew-ruhzeit`](https://github.com/yuseferi/homebrew-ruhzeit) and
installs the latest release.

Already tapped?

```bash
brew install --cask ruhzeit
```

Prefer a direct download? Grab the latest `.zip` — Apple silicon and Intel builds are both published:

**<https://github.com/yuseferi/ruhzeit/releases/latest>**

**On Windows or Linux?** The same releases page has
`ruhzeit-<version>-windows-amd64.zip` and `ruhzeit-<version>-linux-amd64.tar.gz`,
each with a matching `.sha256`:

```bash
# Linux
tar -xzf ruhzeit-<version>-linux-amd64.tar.gz && ./ruhzeit
```

Windows 10/11 ships the WebView2 runtime Ruhzeit needs. The Linux build links
GTK 3 and WebKit2GTK 4.1, so install those first — `libgtk-3-0` and
`libwebkit2gtk-4.1-0` on Debian/Ubuntu (`t64` variants on 24.04+), `gtk3` and
`webkit2gtk-4.1` on Fedora/Arch. See
[Windows and Linux](#windows-and-linux) for what the lite build does and
doesn't include.

Or install with a single command — it picks the right build for your Mac, verifies the checksum, and clears the unsigned-build first-launch block:

```bash
curl -fsSL https://raw.githubusercontent.com/yuseferi/ruhzeit/main/scripts/install.sh | bash
```

> **First launch (unsigned build):** Ruhzeit isn't notarized yet, so macOS
> quarantines a freshly downloaded copy. The Homebrew cask and the one-line
> installer above clear that attribute for you. If you installed the `.zip` by
> hand instead, clear it once:
>
> ```bash
> xattr -dr com.apple.quarantine /Applications/ruhzeit.app
> ```
>
> Or right-click the app in Finder → **Open**. Notarized builds need a paid
> Apple Developer account — see [`NOTARIZATION.md`](NOTARIZATION.md).

That's it. Ruhzeit lives in your menu bar and quietly keeps you on a healthy break rhythm.

---

## Why Ruhzeit

Most break reminders fire at the wrong moment and are easy to ignore. Ruhzeit is built around two ideas:

1. **Don't interrupt real work.** When you're in a call, playing media, or on a muted video tab, Ruhzeit pauses the countdown automatically and resumes when you're free. Meeting time never counts toward your next break.
2. **Make breaks impossible to miss — and easy to take.** A native fullscreen panel covers fullscreen Spaces and every monitor, then returns focus to exactly where you were.

On top of that:

- **Respects your hours** — breaks only fire on the days and times you choose.
- **Counts natural breaks** — real away-from-keyboard time is credited, so you aren't nagged right after a walk.
- **Private by design** — no account, no telemetry, no analytics, no crash reporting, no data collection, and no automatic network calls; the only request is the update check you trigger (see [Privacy](PRIVACY.md)).
- **Menu-bar native** — a small, responsive status item; it stays out of your Dock and out of your way.

---

## Screenshots

### Dashboard

<p align="center">
  <img src="screenshots/dashboard.png" alt="Ruhzeit dashboard showing the next break countdown and stats" width="760">
</p>

### Preferences

Preferences are grouped into four sections — **Breaks**, **Detection**, **Experience**, and **General**:

<table>
  <tr>
    <td width="50%"><img src="screenshots/preferences-breaks.png" alt="Ruhzeit preferences — Breaks: short/long break intervals, durations, and postpone times"></td>
    <td width="50%"><img src="screenshots/preferences-detection.png" alt="Ruhzeit preferences — Detection: pause when idle, count natural breaks, pause during meetings and videos"></td>
  </tr>
  <tr>
    <td width="50%"><img src="screenshots/preferences-experience.png" alt="Ruhzeit preferences — Experience: notifications, theme, accent color, and fullscreen breaks"></td>
    <td width="50%"><img src="screenshots/preferences-general.png" alt="Ruhzeit preferences — General: start at login, show in Dock, menu-bar countdown, and app updates"></td>
  </tr>
</table>

---

## Features

### Break Scheduling

- **Short and long breaks** with fully configurable intervals and durations
- **Flexible controls** — postpone, skip, pause/resume, or take a break right now
- **Working-hours support** so breaks only fire during the days and times you choose
- **Natural-break detection** so real away-from-keyboard time counts as a break

### Smart Busy Detection

Ruhzeit automatically pauses the countdown while you're busy, so meeting time is never counted toward your next break. It detects:

- Microphone activity (meetings, calls, huddles)
- System media playback (Now Playing)
- Frontmost browser video and meeting pages, including muted YouTube and Google Meet

The timer resumes automatically when you're free again. Preferences → Detection shows per-signal status (microphone, Now Playing, browser tab) with a **Test detection** action so you can verify what's being seen. See [Busy Detection in Detail](#busy-detection-in-detail).

### Fullscreen and Multi-Monitor Overlays

- Native macOS `NSPanel` overlays that render on top of fullscreen Spaces
- Option to cover every monitor or only the active screen
- Choose between fullscreen mode or a compact centered card
- Overlay actions: Postpone, quick-snooze **+5m** / **+15m**, and Skip
- Guided box-breathing ring and exercise tips on long breaks

### Wellness Guidance

- Eye, stretch, movement, and breathing tips during breaks
- Guided breathing exercise for long breaks
- Long-break progress indicator and daily break summary

### History & Insights

- Persistent local break history with **7-day** and **30-day** charts
- Current streak, daily breakdown (taken, natural, skipped, postponed), and total break time
- History is stored locally in `~/Library/Application Support/Ruhzeit/stats.ndjson`

### Native macOS Integration

- Menu-bar-first design with a native status item and dynamic icon
- Native notifications with action buttons
- Automatically restores focus to your previous app after breaks, including fullscreen apps
- Keyboard-first break controls (**P** postpone, **Esc** / **Space** skip) with screen-reader labels and reduced-motion support

### Language Support

- **40 languages** out of the box, with the UI, menu bar, notifications, break overlays, and built-in tips translated
- **Language selector** in Preferences → General with **System default** (auto-detects your macOS/OS language) plus explicit language choices (العربية, বাংলা, Čeština, Dansk, Deutsch, Ελληνικά, English, Español, فارسی, Suomi, Filipino, Français, हिन्दी, Hrvatski, Magyar, Bahasa Indonesia, Italiano, 日本語, 한국어, मराठी, Bahasa Melayu, Nederlands, Norsk, Polski, Português, Română, Русский, Svenska, Kiswahili, தமிழ், తెలుగు, ไทย, Türkçe, Українська, اردو, Tiếng Việt, 简体中文, 繁體中文, עברית)
- Changes apply immediately after saving; RTL languages switch layout direction automatically

---

## How It Works

Ruhzeit is built from the ground up for macOS.

- The **scheduler** is a single-goroutine actor backed by a tested state machine
- The **frontend** is Vue, powering the dashboard and preferences UI
- The **break overlay** is rendered through native AppKit panels so it can appear above fullscreen Spaces
- The **busy-detection pipeline** combines microphone, Now Playing, audio-output, and browser-tab heuristics

For a deeper look at the architecture, see [`ARCHITECTURE.md`](ARCHITECTURE.md).

---

## Busy Detection in Detail

Ruhzeit uses multiple signals to automatically pause the break timer while you're occupied:

| Signal | What It Catches |
|---|---|
| **Microphone active** | Meet, Zoom, Teams, Discord, Slack huddles, browser calls, dictation |
| **Now Playing** | Apps and browsers that publish system media state |
| **Browser tab URL heuristic** | Muted frontmost video/meeting pages (YouTube, Google Meet, Netflix, Vimeo, Twitch, Disney+, Hulu, Prime Video, Loom) |

**Supported browsers:** Chrome, Arc, Safari, Brave

> Note: Browser detection currently applies to the **frontmost tab only**. Background muted tabs are not treated as busy.

---

## Display Modes

| Setting | On | Off |
|---|---|---|
| **Fullscreen breaks** | Edge-to-edge overlay on the target screen(s) | Compact centered card |
| **Show on all monitors** | Every connected screen gets an overlay | Only the screen with the mouse cursor |

The overlay system uses native AppKit panels (not regular Wails windows), so it works reliably on fullscreen Spaces.

---

## Configuration

Configuration is stored at:

```
~/Library/Application Support/Ruhzeit/config.json
```

All settings are editable through the Preferences UI. Key options include:

| Category | Settings |
|---|---|
| **Schedule** | Short/long break intervals and durations, postpone durations |
| **Notifications** | Pre-break warnings, timing, action buttons |
| **Display** | Theme, fullscreen overlays, all-monitors mode, exercise tips, breathing guide, accent color |
| **Working Hours** | Enable/disable, weekday selection, start and end times |
| **Idle & Busy** | Pause when idle, idle threshold, natural breaks, meeting/video detection, media counts as activity |
| **Language** | System default (auto-detect) or any of 40 supported languages |

---

## Privacy

**Ruhzeit does not collect any data.** Full details: [`PRIVACY.md`](PRIVACY.md).

Ruhzeit runs entirely on your Mac:

- **No account** and no sign-in
- **No data collection** — no analytics, telemetry, crash reporting, ads, or tracking SDKs
- **Nothing is collected or sent automatically** — no background or automatic network requests
- **The only network call is optional** — "Check for updates" queries GitHub Releases once, only when you click it, and sends no personal data
- **Everything stays on disk, locally** — settings, break history, and logs live under `~/Library/Application Support/Ruhzeit/` and `~/Library/Logs/Ruhzeit/`; you can inspect or delete them anytime
- **Busy detection is local** — it checks whether the microphone is *in use* (not the audio itself), system media state, and (only for the frontmost browser) the active tab URL. None of it leaves your machine.

---

## Requirements

- **macOS** 11 or later (Apple silicon and Intel builds both published)
- **Windows 10/11** and **Linux (amd64)** builds are published as a *lite* edition — see [Windows and Linux](#windows-and-linux) below
- Break overlays work best with the default accessory activation policy. If you enable **Show in Dock**, Ruhzeit uses the regular activation policy, which can reduce its ability to cover fullscreen-app Spaces.

### Windows and Linux

The Windows and Linux builds run the same scheduler, dashboard, preferences and break screen as macOS, but without the native macOS integration:

| | macOS | Windows / Linux |
|---|---|---|
| Break reminder | Native notification with Skip/Postpone buttons | System notification |
| Break screen | Native `NSPanel` overlays, every monitor | The app window, fullscreen if enabled |
| Menu-bar / tray item | Yes | No — closing the window quits |
| Busy detection (calls, video) | Yes | No |
| Idle detection | Yes | No |
| Launch at login | Yes | Not yet |
| Fullscreen-app Spaces | Yes | N/A |

Preferences follow the same split: controls that would do nothing on Windows or Linux (Start at login, Show in Dock, countdown in menu bar, show on all monitors, idle and busy detection) are hidden there rather than shown as dead switches, with a short note explaining why.

This is a deliberate first step: the portable core, config format and UI are shared, so the remaining platform work can land incrementally without forking the app.

---

## FAQ

**Does Ruhzeit need Accessibility or Screen Recording permission?**
No. It uses public system APIs plus a short, read-only AppleScript lookup for the frontmost browser's active tab URL. It never records your screen or keystrokes.

**Does it collect any data?**
No. Ruhzeit does not collect, transmit, sell, or share any personal data. There is no telemetry, no analytics, no crash reporting, and no tracking. Ruhzeit makes no automatic network requests; the only one is the update check you trigger — see [`PRIVACY.md`](PRIVACY.md).

**Will it interrupt me during a call?**
No. Microphone use auto-pauses the schedule, and the countdown resumes when the call ends.

**Why does macOS warn me on first launch?**
The build isn't notarized yet. Use the right-click → **Open** steps above; notarization is on the roadmap.

**Does it work with fullscreen apps?**
Yes. Break overlays are native panels that render above fullscreen Spaces, and can cover every monitor.

---

## Known Limitations

- Browser video detection for muted tabs is currently **frontmost-tab only**
- The Windows and Linux builds are a lite edition: no tray icon, no native overlay panels, no busy or idle detection, and no launch-at-login
- Some media detection relies on Apple-private APIs (`MediaRemote`) and browser scripting fallbacks

---

## Roadmap

- Firefox support for muted-tab detection ([#93](https://github.com/yuseferi/ruhzeit/issues/93))
- Background browser-tab media detection
- First-run guided setup with rhythm presets and break preview ([#97](https://github.com/yuseferi/ruhzeit/issues/97))
- Opt-in automatic update checks and update banner ([#99](https://github.com/yuseferi/ruhzeit/issues/99))
- Custom exercise and break-tip editor ([#94](https://github.com/yuseferi/ruhzeit/issues/94))
- Break sounds, end-of-break cues, and ambient audio ([#95](https://github.com/yuseferi/ruhzeit/issues/95))
- Additional break-screen styles ([#96](https://github.com/yuseferi/ruhzeit/issues/96))
- Windows/Linux tray, idle detection, launch at login, and notification actions ([#102](https://github.com/yuseferi/ruhzeit/issues/102), [#103](https://github.com/yuseferi/ruhzeit/issues/103), [#104](https://github.com/yuseferi/ruhzeit/issues/104))
- Code signing and notarized distribution (see [`NOTARIZATION.md`](NOTARIZATION.md))

Have an idea or a bug to report? [Open an issue](https://github.com/yuseferi/ruhzeit/issues) — feature requests are welcome.

---

## Development

### Start Development Mode

```bash
wails3 dev -config build/config.yml
```

### Debug Logging

Ruhzeit supports runtime log levels via the `RUHZEIT_LOG_LEVEL` environment variable:

```bash
RUHZEIT_LOG_LEVEL=debug wails3 dev -config build/config.yml
```

Available levels: `debug`, `info`, `warn`, `error`

Logs are also written to:

```
~/Library/Logs/Ruhzeit/ruhzeit.log
```

### Clean Restart

Because `wails3 dev` may keep a stale Go/cgo process alive while front-end assets hot-reload, a clean restart is sometimes helpful when working on native macOS code:

```bash
pkill -9 ruhzeit
go clean -cache
wails3 dev -config build/config.yml
```

### Build from Source

**Prerequisites:**

- Go 1.26+
- Node.js 18+
- [Wails v3 CLI](https://v3.wails.io/)
- Xcode Command Line Tools

```bash
git clone https://github.com/yuseferi/ruhzeit.git
cd ruhzeit

go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
wails3 package
```

The packaged app will be at `build/bin/ruhzeit.app`. (`make build` runs the same packaging step; `wails3 build` alone produces the raw binary at `build/bin/ruhzeit`.)

**Run it:**

```bash
open build/bin/ruhzeit.app
```

**Install locally to `/Applications`:**

```bash
make install-local
```

This runs a fresh production build and replaces `/Applications/ruhzeit.app`. If macOS blocks the first launch, use the `xattr` command from [Install](#install).

### Project Structure

```text
ruhzeit/
├── main.go
├── ARCHITECTURE.md
├── internal/
│   ├── breakapp/      # Wails-bound app facade
│   ├── clock/         # Clock abstraction (+ fake clock for tests)
│   ├── config/        # Config model and persistence
│   ├── i18n/          # Backend message catalogs (40 languages)
│   ├── log/           # slog logger setup
│   ├── macos/         # AppKit / CoreAudio / MediaRemote bridge
│   ├── platform/      # OS seam and capability flags
│   ├── scheduler/     # Actor-based break scheduler + tests
│   ├── stats/         # Persistent local break history
│   ├── tips/          # Wellness tips catalog
│   ├── update/        # Explicit GitHub release update check
│   └── version/       # Injected release version
├── frontend/
│   └── src/
│       ├── lib/       # API client, reactive store, i18n, stats
│       ├── locales/   # 40 translation catalogs
│       ├── views/     # Dashboard, break, preferences, welcome
│       ├── components/
│       └── composables/
└── build/
    └── icons/
```

### Testing

**Backend:**

> The Go `//go:embed` directive needs `frontend/dist` to exist. On a clean
> checkout, build it first (`cd frontend && npm ci && npm run build`) or seed
> an empty one: `mkdir -p frontend/dist && touch frontend/dist/.gitkeep`.
> `make test` seeds it automatically.

```bash
go build ./internal/... .
go vet ./internal/... .
go test -race ./internal/... .
```

The explicit package list (instead of `./...`) keeps Go tooling out of
`frontend/node_modules`, where some npm packages ship Go source.

**Frontend:**

```bash
make bindings   # required before a fresh Vite build (make check does this)
cd frontend
npm run lint
npm run test
npm run build
```

**Cross-platform compile check:**

```bash
GOOS=linux CGO_ENABLED=0 go build -tags purego ./internal/... .
GOOS=windows CGO_ENABLED=0 go build ./internal/... .
```

That only proves the pure-Go core type-checks. CI also runs a real `wails3 build` on `ubuntu-24.04` and `windows-latest` (job `Package`), which is what catches GTK/WebKit and Windows toolchain problems.

### Releases

**Local release helper** — build both macOS zips and update `Casks/ruhzeit.rb` with the new version and checksums:

```bash
scripts/release.sh 1.0.2
# or
make release VERSION=1.0.2
```

This produces `dist/ruhzeit-1.0.2-arm64-macos.zip` and `dist/ruhzeit-1.0.2-amd64-macos.zip`.

**Automatic releases** — Ruhzeit uses **semantic-release** on `main`. Versions, tags, and GitHub releases are created from commit messages, then the asset workflow uploads zips for both architectures. Use [Conventional Commits](https://www.conventionalcommits.org/):

| Prefix | Release Type |
|---|---|
| `fix:` | Patch |
| `feat:` | Minor |
| `feat!:` or `BREAKING CHANGE:` | Major |

```text
feat: add muted browser video detection
fix: pause scheduler while media is playing
docs: update Homebrew install instructions
```

### Signing & notarization

Release builds are signed and notarized when the Apple Developer/notary secrets
are configured; otherwise the workflow falls back to an unsigned build. Setup
and the full secret list are documented in [`NOTARIZATION.md`](NOTARIZATION.md).

---

## Contributing

Contributions, ideas, and bug reports are welcome. Please open an issue or pull request on [GitHub](https://github.com/yuseferi/ruhzeit).

---

## License

[MIT](LICENSE) © Ruhzeit Contributors

---

## Links

- **Website:** <https://yuseferi.github.io/ruhzeit/>
- **Privacy policy:** [`PRIVACY.md`](PRIVACY.md)
- **Repository:** <https://github.com/yuseferi/ruhzeit>
- **Issues:** <https://github.com/yuseferi/ruhzeit/issues>
- **Releases:** <https://github.com/yuseferi/ruhzeit/releases>

<p align="center">
  <br>
  If Ruhzeit helps you take better breaks, a ⭐ on GitHub helps other people find it.
</p>
