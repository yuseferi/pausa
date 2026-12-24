//go:build darwin

package macos

/*
#include <stdlib.h>
#include "bridge.h"
*/
import "C"
import (
	"sync"
	"unsafe"
)

// ScreenCount returns the number of attached displays.
func ScreenCount() int { return int(C.ruhzeit_screen_count()) }

// BringMainWindowForward moves the Wails main window to the current Space
// and makes it key.
func BringMainWindowForward() {
	C.ruhzeit_window_bring_to_current_space()
}

// SetAccessoryActivationPolicy switches the app to "accessory" mode (no
// Dock icon, can float over fullscreen apps). This must be called before
// any break overlay is shown — without it, macOS won't allow our windows
// to appear on a fullscreen-app Space. Idempotent.
func SetAccessoryActivationPolicy() {
	C.ruhzeit_app_set_accessory()
}

// SetRegularActivationPolicy switches the app back to "regular" mode,
// showing a Dock icon. Overlays may lose the ability to cover
// fullscreen-app Spaces while in this mode. Idempotent.
func SetRegularActivationPolicy() {
	C.ruhzeit_app_set_regular_policy()
}

// OverlayAction enumerates the user actions exposed on the overlay UI.
type OverlayAction int

const (
	OverlaySkip     OverlayAction = 1
	OverlayPostpone OverlayAction = 2
	OverlaySnooze5  OverlayAction = 3
	OverlaySnooze15 OverlayAction = 4
)

var (
	overlayMu      sync.RWMutex
	overlayHandler func(OverlayAction)
)

// SetOverlayActionHandler registers a callback invoked when the user
// clicks one of the buttons (Skip / Postpone) inside the native break
// overlay. Pass nil to unregister.
func SetOverlayActionHandler(h func(OverlayAction)) {
	overlayMu.Lock()
	overlayHandler = h
	overlayMu.Unlock()
}

//export ruhzeitOverlayAction
func ruhzeitOverlayAction(action C.int) {
	overlayMu.RLock()
	h := overlayHandler
	overlayMu.RUnlock()
	if h == nil {
		return
	}
	go h(OverlayAction(action))
}

// OverlayOptions controls how break overlays are rendered.
type OverlayOptions struct {
	Kind              string // "short" or "long"
	Title             string // "Short Break" / "Long Break"
	Timer             string // initial countdown text ("00:20")
	Tip               string // exercise tip text
	HexAccent         string // gradient base color (e.g. "#0ea5e9")
	RemainingLabel    string // "REMAINING"
	BreatheLabel      string // "Breathe"
	SkipLabel         string // "Skip"
	PostponeLabel     string // "Postpone"
	Snooze5Label      string // "+5m"
	Snooze15Label     string // "+15m"
	ShowActions       bool   // render action buttons
	Fullscreen        bool   // true = edge-to-edge; false = ~720x520 centered card
	CurrentScreenOnly bool   // true = overlay only the screen with the cursor
}

// CreateOverlays opens a richly-styled break overlay panel. By default
// every connected screen is overlaid edge-to-edge; use OverlayOptions to
// switch to compact (windowed) or current-screen-only mode.
func CreateOverlays(opts OverlayOptions) {
	cKind := C.CString(opts.Kind)
	cTitle := C.CString(opts.Title)
	cTimer := C.CString(opts.Timer)
	cTip := C.CString(opts.Tip)
	cAccent := C.CString(opts.HexAccent)
	cRemaining := C.CString(opts.RemainingLabel)
	cBreathe := C.CString(opts.BreatheLabel)
	cSkip := C.CString(opts.SkipLabel)
	cPostpone := C.CString(opts.PostponeLabel)
	cSnooze5 := C.CString(opts.Snooze5Label)
	cSnooze15 := C.CString(opts.Snooze15Label)
	defer C.free(unsafe.Pointer(cKind))
	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cTimer))
	defer C.free(unsafe.Pointer(cTip))
	defer C.free(unsafe.Pointer(cAccent))
	defer C.free(unsafe.Pointer(cRemaining))
	defer C.free(unsafe.Pointer(cBreathe))
	defer C.free(unsafe.Pointer(cSkip))
	defer C.free(unsafe.Pointer(cPostpone))
	defer C.free(unsafe.Pointer(cSnooze5))
	defer C.free(unsafe.Pointer(cSnooze15))

	sa, fs, co := C.int(0), C.int(0), C.int(0)
	if opts.ShowActions {
		sa = 1
	}
	if opts.Fullscreen {
		fs = 1
	}
	if opts.CurrentScreenOnly {
		co = 1
	}
	C.ruhzeit_overlays_create(cKind, cTitle, cTimer, cTip, cRemaining, cBreathe, cSkip, cPostpone, cSnooze5, cSnooze15, cAccent, sa, fs, co)
}

// UpdateOverlayTimer changes the displayed timer on all overlay windows.
func UpdateOverlayTimer(timer string) {
	c := C.CString(timer)
	defer C.free(unsafe.Pointer(c))
	C.ruhzeit_overlays_update_timer(c)
}

// CloseOverlays dismisses any open overlay windows.
func CloseOverlays() { C.ruhzeit_overlays_close() }
