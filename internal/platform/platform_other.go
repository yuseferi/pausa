//go:build !darwin

package platform

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"ruhzeit/internal/config"
)

var desktopNotifications = notifications.New()

// NotificationServices returns the Wails services needed for notifications
// on non-macOS platforms.
func NotificationServices() []application.Service {
	return []application.Service{application.NewService(desktopNotifications)}
}

// This file provides the baseline implementation for platforms without a
// native bridge. On Windows and Linux the app still runs — the Wails window is
// the whole UI, and notifications go through the Wails notification service
// (D-Bus on Linux, WinRT/toast on Windows) — but tray, busy detection, idle
// detection and multi-screen overlays are unavailable. Other GOOS values fall
// back to the same no-ops so the module keeps cross-compiling.

type nopStatusBar struct{}

func (nopStatusBar) SetTitle(string)                 {}
func (nopStatusBar) SetBuiltinIcon(StatusIconState)  {}
func (nopStatusBar) SetImage([]byte)                 {}
func (nopStatusBar) AddItem(MenuTag, string, func()) {}
func (nopStatusBar) AddDisabled(MenuTag, string)     {}
func (nopStatusBar) AddSeparator()                   {}
func (nopStatusBar) UpdateItem(MenuTag, string)      {}
func (nopStatusBar) SetItemHidden(MenuTag, bool)     {}
func (nopStatusBar) Teardown()                       {}

// SetupStatusBar returns a no-op status bar.
func SetupStatusBar(string) StatusBar { return nopStatusBar{} }

// InitNotifications is a no-op: the notifications service is started by the
// Wails application lifecycle.
func InitNotifications(ctx context.Context) error { return nil }

// CloseNotifications is a no-op: the notifications service shuts down with
// the Wails application.
func CloseNotifications(ctx context.Context) {}

// Notify posts a desktop notification through the Wails notifications service.
func Notify(ctx context.Context, title, body string, withActions, withSound bool) {
	if err := desktopNotifications.SendNotification(notifications.NotificationOptions{
		ID:    fmt.Sprintf("ruhzeit-break-%d", time.Now().UnixNano()),
		Title: title,
		Body:  body,
		Sound: &notifications.NotificationSound{Silent: !withSound},
	}); err != nil {
		slog.Warn("desktop notification failed", "err", err)
	}
}

// SetNotificationHandler is a no-op.
func SetNotificationHandler(func(NotifAction)) {}

// FrontmostApp always reports unknown.
func FrontmostApp() string { return "" }

// HideSelfAndActivate is a no-op.
func HideSelfAndActivate(string) {}

// ScreenCount reports a single display.
func ScreenCount() int { return 1 }

// SetAccessoryActivationPolicy is a no-op.
func SetAccessoryActivationPolicy() {}

// SetRegularActivationPolicy is a no-op.
func SetRegularActivationPolicy() {}

// SetLoginItemEnabled always fails on unsupported platforms.
func SetLoginItemEnabled(bool) bool { return false }

// SetOverlayActionHandler is a no-op.
func SetOverlayActionHandler(func(OverlayAction)) {}

// CreateOverlays is a no-op.
func CreateOverlays(OverlayOptions) {}

// UpdateOverlayTimer is a no-op.
func UpdateOverlayTimer(string) {}

// CloseOverlays is a no-op.
func CloseOverlays() {}

type nopBusy struct{}

func (nopBusy) BusyState() (string, bool)         { return "", false }
func (nopBusy) DetectionHealth() DetectionHealth  { return DetectionHealth{} }
func (nopBusy) RefreshDetection() DetectionHealth { return DetectionHealth{} }
func (nopBusy) Close()                            {}

// NewBusySource returns a source that never reports busy.
func NewBusySource() BusySource { return nopBusy{} }

// SystemLanguage reports the preferred language from the process locale.
func SystemLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); v != "" {
			return config.NormalizeSystemLanguage(v)
		}
	}
	return config.LanguageEnglish
}

type nopIdle struct{}

func (nopIdle) IdleFor() time.Duration { return 0 }

// NewIdleSource returns a source that never reports idle.
func NewIdleSource() IdleSource { return nopIdle{} }
