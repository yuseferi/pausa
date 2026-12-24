//go:build darwin

package platform

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"ruhzeit/internal/config"
	"ruhzeit/internal/macos"
)

// NotificationServices returns no extra Wails services on macOS: the native
// Objective-C bridge owns notifications.
func NotificationServices() []application.Service { return nil }

// darwinStatusBar adapts *macos.StatusBar to the platform.StatusBar interface.
// The bridge uses its own MenuTag/StatusIconState types, so the adapter is the
// single place that translates between the two.
type darwinStatusBar struct{ inner *macos.StatusBar }

func init() {
	// macOS has the full native stack: NSPanel overlays, a real status item,
	// a dock/accessory policy switch, a login item, and both auto-pause
	// detectors.
	Caps = Capabilities{
		NativeOverlays: true,
		SystemTray:     true,
		DockIcon:       true,
		LoginItem:      true,
		BusyDetection:  true,
		IdleDetection:  true,
	}
}

var _ StatusBar = darwinStatusBar{}

func (b darwinStatusBar) SetTitle(title string) { b.inner.SetTitle(title) }

func (b darwinStatusBar) SetBuiltinIcon(state StatusIconState) {
	b.inner.SetBuiltinIcon(macos.StatusIconState(state))
}

func (b darwinStatusBar) SetImage(pngData []byte) { b.inner.SetImage(pngData) }

func (b darwinStatusBar) AddItem(tag MenuTag, title string, onClick func()) {
	b.inner.AddItem(macos.MenuTag(tag), title, onClick)
}

func (b darwinStatusBar) AddDisabled(tag MenuTag, title string) {
	b.inner.AddDisabled(macos.MenuTag(tag), title)
}

func (b darwinStatusBar) AddSeparator() { b.inner.AddSeparator() }

func (b darwinStatusBar) UpdateItem(tag MenuTag, title string) {
	b.inner.UpdateItem(macos.MenuTag(tag), title)
}

func (b darwinStatusBar) SetItemHidden(tag MenuTag, hidden bool) {
	b.inner.SetItemHidden(macos.MenuTag(tag), hidden)
}

func (b darwinStatusBar) Teardown() { b.inner.Teardown() }

// darwinBusySource adapts *macos.BusySource to platform.BusySource and maps
// its health types onto the platform-facing diagnostics shape.
type darwinBusySource struct{ inner *macos.BusySource }

func (b darwinBusySource) BusyState() (string, bool) { return b.inner.BusyState() }
func (b darwinBusySource) Close()                    { b.inner.Close() }

func (b darwinBusySource) DetectionHealth() DetectionHealth {
	return convertDetectionHealth(b.inner.Health())
}

func (b darwinBusySource) RefreshDetection() DetectionHealth {
	return convertDetectionHealth(b.inner.SampleNow())
}

func convertDetectionHealth(h macos.BusyHealth) DetectionHealth {
	out := DetectionHealth{
		SampledAt: h.SampledAt,
		Busy:      h.Busy,
		Reason:    h.Reason,
		Signals:   make([]DetectionSignal, 0, len(h.Signals)),
	}
	for _, s := range h.Signals {
		out.Signals = append(out.Signals, DetectionSignal{
			ID:     s.ID,
			Label:  s.Label,
			State:  DetectionState(s.State),
			Detail: s.Detail,
		})
	}
	return out
}

// Compile-time guarantees for the remaining platform interfaces.
var (
	_ BusySource = darwinBusySource{}
	_ IdleSource = macos.IdleSource{}
)

// SetupStatusBar installs the menu-bar item and returns its handle.
func SetupStatusBar(title string) StatusBar {
	return darwinStatusBar{inner: macos.SetupStatusBar(title)}
}

// InitNotifications is a no-op: the macOS bridge owns its own
// UNUserNotificationCenter delegate and authorization flow.
func InitNotifications(context.Context) error { return nil }

// CloseNotifications is a no-op on macOS.
func CloseNotifications(context.Context) {}

// Notify posts a native notification, optionally with action buttons/sound.
func Notify(_ context.Context, title, body string, withActions, withSound bool) {
	macos.Notify(title, body, withActions, withSound)
}

// SetNotificationHandler registers the callback for notification buttons.
func SetNotificationHandler(h func(NotifAction)) {
	macos.SetNotificationHandler(func(a macos.NotifAction) { h(NotifAction(a)) })
}

// FrontmostApp returns the bundle id of the frontmost app ("" if unknown).
func FrontmostApp() string { return macos.FrontmostApp() }

// HideSelfAndActivate deactivates Ruhzeit and reactivates the given app.
func HideSelfAndActivate(bundleID string) { macos.HideSelfAndActivate(bundleID) }

// ScreenCount returns the number of attached displays.
func ScreenCount() int { return macos.ScreenCount() }

// SetAccessoryActivationPolicy hides Ruhzeit from the Dock (menu-bar only).
func SetAccessoryActivationPolicy() { macos.SetAccessoryActivationPolicy() }

// SetRegularActivationPolicy shows Ruhzeit in the Dock.
func SetRegularActivationPolicy() { macos.SetRegularActivationPolicy() }

// SetLoginItemEnabled toggles launch-at-login; returns false on failure.
func SetLoginItemEnabled(enabled bool) bool { return macos.SetLoginItemEnabled(enabled) }

// SetOverlayActionHandler registers the callback for overlay buttons.
func SetOverlayActionHandler(h func(OverlayAction)) {
	macos.SetOverlayActionHandler(func(a macos.OverlayAction) { h(OverlayAction(a)) })
}

// CreateOverlays renders the break overlay on the target screen(s).
func CreateOverlays(opts OverlayOptions) {
	macos.CreateOverlays(macos.OverlayOptions{
		Kind:              opts.Kind,
		Title:             opts.Title,
		Timer:             opts.Timer,
		Tip:               opts.Tip,
		HexAccent:         opts.HexAccent,
		RemainingLabel:    opts.RemainingLabel,
		BreatheLabel:      opts.BreatheLabel,
		SkipLabel:         opts.SkipLabel,
		PostponeLabel:     opts.PostponeLabel,
		Snooze5Label:      opts.Snooze5Label,
		Snooze15Label:     opts.Snooze15Label,
		ShowActions:       opts.ShowActions,
		Fullscreen:        opts.Fullscreen,
		CurrentScreenOnly: opts.CurrentScreenOnly,
	})
}

// UpdateOverlayTimer updates the countdown shown on the overlay.
func UpdateOverlayTimer(timer string) { macos.UpdateOverlayTimer(timer) }

// CloseOverlays dismisses every break overlay.
func CloseOverlays() { macos.CloseOverlays() }

// NewBusySource returns the macOS busy detector and starts its sampler.
func NewBusySource() BusySource {
	return darwinBusySource{inner: macos.NewBusySource()}
}

// SystemLanguage reports the OS preferred language as a supported code.
func SystemLanguage() string {
	return config.NormalizeSystemLanguage(macos.SystemLanguage())
}

// NewIdleSource returns the macOS idle probe.
func NewIdleSource() IdleSource { return macos.IdleSource{} }
