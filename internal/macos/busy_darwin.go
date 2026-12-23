//go:build darwin

package macos

/*
#include "bridge.h"
*/
import "C"

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// BusyKind enumerates the reasons the user is considered "busy" and breaks
// should be auto-paused. Multiple reasons can be true simultaneously.
type BusyKind uint8

const (
	BusyMicrophone   BusyKind = 1 << iota // a meeting / call / dictation
	BusyMediaPlaying                      // YouTube / Spotify / video tab playing
)

// BusyState reports which busy signals are currently active. Returns 0
// when the user is free (no busy signal active).
type BusyState uint8

// IsBusy reports whether any busy signal is active.
func (s BusyState) IsBusy() bool { return s != 0 }

// Has reports whether a particular kind is set.
func (s BusyState) Has(k BusyKind) bool { return uint8(s)&uint8(k) != 0 }

// String returns a short human label for status display.
func (s BusyState) String() string {
	if s == 0 {
		return ""
	}
	switch {
	case s.Has(BusyMicrophone) && s.Has(BusyMediaPlaying):
		return "in call · media"
	case s.Has(BusyMicrophone):
		return "in a meeting"
	case s.Has(BusyMediaPlaying):
		return "media playing"
	}
	return ""
}

// BusySignalState describes one detector's latest reading for diagnostics.
type BusySignalState string

const (
	BusySignalIdle        BusySignalState = "idle"
	BusySignalActive      BusySignalState = "active"
	BusySignalUnavailable BusySignalState = "unavailable"
)

// BusySignal is one detection source's latest status.
type BusySignal struct {
	ID     string          `json:"id"`
	Label  string          `json:"label"`
	State  BusySignalState `json:"state"`
	Detail string          `json:"detail,omitempty"`
}

// BusyHealth is a snapshot of the busy-detection pipeline for diagnostics.
type BusyHealth struct {
	SampledAt time.Time    `json:"sampledAt"`
	Busy      bool         `json:"busy"`
	Reason    string       `json:"reason,omitempty"`
	Signals   []BusySignal `json:"signals"`
}

// BusySource implements scheduler.BusySource by polling a few macOS-native
// signals:
//  1. microphone in use (strong meeting/call signal)
//  2. system Now Playing API (when browsers/apps publish there)
//  3. frontmost-browser URL heuristic (muted YouTube/Meet/Netflix tabs)
//
// Output-device activity (kAudioDevicePropertyDeviceIsRunningSomewhere) is
// deliberately NOT used: it reports whether any process holds the output
// device open, which apps like Spotube keep doing while idle, so it produced
// false "media playing" readings. The Now Playing API reflects actual
// playback and is the reliable signal.
type BusySource struct {
	mu sync.Mutex

	// cached reading served to BusyState(). Updated by the sampler
	// goroutine so the expensive native/AppleScript detection never runs on
	// a caller's goroutine (notably the scheduler actor).
	cachedLabel     string
	cachedBusy      bool
	cachedSignals   []BusySignal
	cachedSampledAt time.Time

	// change-only logging latch
	havePrev    bool
	prevMic     bool
	prevNowPlay bool
	prevBrowser bool
	prevReason  string
	prevSince   time.Time
	// Diagnostic availability latches so degraded sources are logged on
	// transition instead of every 2s.
	prevNowPlayingUnavailable bool
	prevBrowserErr            string

	// sampleMu serializes sample() so a manual "Test detection" refresh
	// cannot interleave with the background sampler.
	sampleMu sync.Mutex

	// Background sampler lifecycle.
	startOnce sync.Once
	closeOnce sync.Once
	cancel    context.CancelFunc
	done      chan struct{}
}

// busySampleInterval is how often the background sampler refreshes the
// cached reading. It is shorter than the scheduler's BusyPollInterval so a
// poll never sees a reading older than one poll interval.
const busySampleInterval = 2 * time.Second

// NewBusySource returns a configured BusySource and starts its background
// sampler. Call Close to stop the sampler.
func NewBusySource() *BusySource {
	bs := &BusySource{}
	bs.start()
	return bs
}

// start launches the background sampler exactly once.
func (b *BusySource) start() {
	b.startOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		b.cancel = cancel
		b.done = make(chan struct{})
		go b.loop(ctx)
	})
}

// loop periodically samples busy signals on its own goroutine.
func (b *BusySource) loop(ctx context.Context) {
	defer close(b.done)
	// Sample immediately so the first scheduler poll has data.
	b.sample()
	t := time.NewTicker(busySampleInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.sample()
		}
	}
}

// Close stops the background sampler. Safe to call multiple times and from
// any goroutine.
func (b *BusySource) Close() {
	b.closeOnce.Do(func() {
		if b.cancel != nil {
			b.cancel()
			<-b.done
		}
	})
}

// BusyState returns the most recent sampled busy label and whether the user
// is busy. It is a cheap, non-blocking read: the expensive native and
// AppleScript detection happens on the sampler goroutine, so the scheduler
// actor never stalls waiting on IOKit/osascript.
func (b *BusySource) BusyState() (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cachedLabel, b.cachedBusy
}

// Health returns the most recent per-signal diagnostics without sampling
// again. Cheap and safe to call from any goroutine.
func (b *BusySource) Health() BusyHealth {
	b.mu.Lock()
	defer b.mu.Unlock()
	signals := make([]BusySignal, len(b.cachedSignals))
	copy(signals, b.cachedSignals)
	return BusyHealth{
		SampledAt: b.cachedSampledAt,
		Busy:      b.cachedBusy,
		Reason:    b.cachedLabel,
		Signals:   signals,
	}
}

// SampleNow forces an immediate detection pass (used by the preferences
// "Test detection" action) and returns its diagnostics.
func (b *BusySource) SampleNow() BusyHealth {
	b.sample()
	return b.Health()
}

// sample performs one detection pass and refreshes the cached reading.
func (b *BusySource) sample() {
	b.sampleMu.Lock()
	defer b.sampleMu.Unlock()

	// Native detectors.
	mic := C.ruhzeit_busy_microphone_active() != 0
	npStatus := int(C.ruhzeit_busy_now_playing_status())
	nowPlaying := npStatus == 1

	// Browser heuristic: catches muted YouTube / Meet tabs when the browser is
	// the frontmost app. This is intentionally conservative — we don't inspect
	// background tabs for privacy and reliability reasons.
	probe := frontmostBrowserProbe()
	browserMedia := probe.Media
	browserHost := probe.Host

	micSignal := BusySignal{
		ID:     "microphone",
		Label:  "Microphone",
		State:  BusySignalIdle,
		Detail: "No input device in use",
	}
	if mic {
		micSignal.State = BusySignalActive
		micSignal.Detail = "Input device in use (call, meeting, or dictation)"
	}

	npSignal := BusySignal{
		ID:     "now_playing",
		Label:  "Now Playing",
		State:  BusySignalIdle,
		Detail: "Nothing playing",
	}
	switch {
	case npStatus == 1:
		npSignal.State = BusySignalActive
		npSignal.Detail = "Media is playing"
	case npStatus < 0:
		npSignal.State = BusySignalUnavailable
		npSignal.Detail = "MediaRemote unavailable or timed out"
	}

	browserSignal := BusySignal{
		ID:    "browser",
		Label: "Browser tab",
		State: BusySignalIdle,
	}
	switch {
	case probe.Err != "":
		browserSignal.State = BusySignalUnavailable
		browserSignal.Detail = probe.Err
	case !probe.Supported:
		browserSignal.Detail = "Frontmost app is not a supported browser"
	case probe.Media:
		browserSignal.State = BusySignalActive
		browserSignal.Detail = strings.TrimSpace(probe.Browser + " · " + browserHost)
	case probe.URL != "":
		browserSignal.Detail = strings.TrimSpace(probe.Browser + " · no video or meeting page")
	default:
		browserSignal.Detail = probe.Browser + " · no active window"
	}

	media := nowPlaying || browserMedia

	var state BusyState
	if mic {
		state |= BusyState(BusyMicrophone)
	}
	if media {
		state |= BusyState(BusyMediaPlaying)
	}
	reason := state.String()

	// Per-poll detail (verbose; enable with RUHZEIT_LOG_LEVEL=debug).
	slog.Debug("busy poll",
		"mic", mic,
		"nowPlaying", nowPlaying,
		"nowPlayingStatus", npStatus,
		"browserMedia", browserMedia,
		"browserHost", browserHost,
		"browserErr", probe.Err,
		"combined", reason)

	b.logChange(mic, nowPlaying, browserMedia, reason, browserHost)
	b.logNowPlayingAvailability(npStatus >= 0)
	b.logBrowserProbe(probe.Err)

	b.mu.Lock()
	b.cachedLabel = reason
	b.cachedBusy = state.IsBusy()
	b.cachedSignals = []BusySignal{micSignal, npSignal, browserSignal}
	b.cachedSampledAt = time.Now()
	b.mu.Unlock()
}

// logNowPlayingAvailability warns once when MediaRemote becomes unavailable
// and logs recovery, rather than spamming every sample.
func (b *BusySource) logNowPlayingAvailability(ok bool) {
	b.mu.Lock()
	wasUnavailable := b.prevNowPlayingUnavailable
	b.prevNowPlayingUnavailable = !ok
	b.mu.Unlock()
	switch {
	case !ok && !wasUnavailable:
		slog.Warn("now playing detection unavailable", "detail", "MediaRemote unavailable or timed out")
	case ok && wasUnavailable:
		slog.Info("now playing detection recovered")
	}
}

// logBrowserProbe logs osascript failures/timeouts on transition and clears
// the warning when the browser lookup works again.
func (b *BusySource) logBrowserProbe(errMsg string) {
	b.mu.Lock()
	prev := b.prevBrowserErr
	b.prevBrowserErr = errMsg
	b.mu.Unlock()
	switch {
	case errMsg != "" && errMsg != prev:
		slog.Warn("browser detection unavailable", "detail", errMsg)
	case errMsg == "" && prev != "":
		slog.Info("browser detection recovered")
	}
}

func (b *BusySource) logChange(mic, nowPlaying, browserMedia bool, reason, browserHost string) {
	b.mu.Lock()
	now := time.Now()
	if b.havePrev &&
		b.prevMic == mic &&
		b.prevNowPlay == nowPlaying &&
		b.prevBrowser == browserMedia &&
		b.prevReason == reason {
		b.mu.Unlock()
		return
	}
	attrs := []any{
		"mic", mic,
		"nowPlaying", nowPlaying,
		"browserMedia", browserMedia,
		"browserHost", browserHost,
		"label", reason,
	}
	hadPrev := b.havePrev
	if hadPrev {
		attrs = append(attrs, "prevHeldFor", now.Sub(b.prevSince).Round(time.Second).String())
	}
	b.havePrev = true
	b.prevMic = mic
	b.prevNowPlay = nowPlaying
	b.prevBrowser = browserMedia
	b.prevReason = reason
	b.prevSince = now
	b.mu.Unlock()

	// Log outside the lock so a slow log sink can never stall BusyState()
	// (and therefore the scheduler actor) on the cache lock.
	if hadPrev {
		slog.Info("busy state changed", attrs...)
	} else {
		slog.Info("busy state initial", attrs...)
	}
}

// browserProbe is the result of probing the frontmost browser's active tab.
type browserProbe struct {
	Media     bool
	URL       string
	Host      string
	Browser   string
	Supported bool
	// Err is non-empty when the probe itself failed (for example osascript
	// timed out); callers surface this as an unavailable signal rather than
	// silently reporting "not busy".
	Err string
}

// frontmostBrowserProbe probes the frontmost browser's active tab URL for a
// known video/meeting page. Unknown frontmost apps are an idle, supported
// result (nothing to inspect). osascript failures/timeouts are returned as
// probe.Err so the caller can report the browser signal as unavailable.
func frontmostBrowserProbe() browserProbe {
	front := FrontmostApp()
	var app, script string
	switch front {
	case "com.google.Chrome", "Google Chrome":
		app, script = "Google Chrome", chromeLikeURLScript("Google Chrome")
	case "company.thebrowser.Browser", "Arc":
		app, script = "Arc", chromeLikeURLScript("Arc")
	case "com.apple.Safari", "Safari":
		app, script = "Safari", safariURLScript()
	case "com.brave.Browser", "Brave Browser":
		app, script = "Brave Browser", chromeLikeURLScript("Brave Browser")
	default:
		return browserProbe{}
	}

	raw, err := runAppleScript(script)
	if err != nil {
		return browserProbe{Browser: app, Supported: true, Err: err.Error()}
	}
	return browserProbe{
		Media:     mediaURL(raw),
		URL:       raw,
		Host:      hostOnly(raw),
		Browser:   app,
		Supported: true,
	}
}

func chromeLikeURLScript(app string) string {
	return `tell application "` + app + `"
    if not (exists front window) then return ""
    try
        return URL of active tab of front window
    on error
        return ""
    end try
end tell`
}

func safariURLScript() string {
	return `tell application "Safari"
    if not (exists front window) then return ""
    try
        return URL of current tab of front window
    on error
        return ""
    end try
end tell`
}

func runAppleScript(script string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "osascript", "-e", script)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("osascript timed out after 500ms")
		}
		return "", fmt.Errorf("osascript failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func mediaURL(raw string) bool {
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	path := strings.ToLower(u.Path)
	switch host {
	case "youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be", "tv.youtube.com":
		return true
	case "meet.google.com":
		return true
	case "netflix.com", "vimeo.com", "player.vimeo.com", "twitch.tv", "player.twitch.tv", "disneyplus.com", "hulu.com", "primevideo.com":
		return true
	case "loom.com":
		return strings.Contains(path, "/share/") || strings.Contains(path, "/embed/")
	}
	return false
}

func hostOnly(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}
