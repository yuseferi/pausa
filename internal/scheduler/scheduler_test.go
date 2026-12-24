package scheduler

import (
	"context"
	"sync"
	"testing"
	"time"

	"ruhzeit/internal/clock"
	"ruhzeit/internal/config"
)

// testHarness wires up a scheduler with a fake clock and a drainable event
// channel. All durations are kept short so test math stays obvious.
type testHarness struct {
	t      *testing.T
	clk    *clock.FakeClock
	cfg    config.Config
	cfgCh  chan config.Config
	idle   *fakeIdle
	busy   *fakeBusy
	sched  *Scheduler
	cancel context.CancelFunc
	events []Event
	stats  chan StatsEvent
}

type fakeIdle struct{ d time.Duration }

func (f *fakeIdle) IdleFor() time.Duration { return f.d }

type fakeBusy struct {
	mu    sync.Mutex
	label string
	busy  bool
}

func (f *fakeBusy) BusyState() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.label, f.busy
}

func (f *fakeBusy) set(busy bool, label string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.busy = busy
	f.label = label
}

func newHarness(t *testing.T) *testHarness {
	return newHarnessAt(t, time.Unix(1_700_000_000, 0), nil)
}

// newHarnessAt is like newHarness but anchors the fake clock at a specific
// instant and lets the test tweak the config before the scheduler starts.
func newHarnessAt(t *testing.T, start time.Time, modify func(*config.Config)) *testHarness {
	t.Helper()
	cfg := config.Default()
	// Squash everything to seconds for fast tests
	cfg.Schedule.ShortInterval = config.Duration(10 * time.Second)
	cfg.Schedule.ShortDuration = config.Duration(2 * time.Second)
	cfg.Schedule.LongDuration = config.Duration(5 * time.Second)
	cfg.Schedule.LongEvery = 3
	cfg.Schedule.PostponeShort = config.Duration(3 * time.Second)
	cfg.Schedule.PostponeLong = config.Duration(4 * time.Second)
	cfg.Notification.WarnShort = config.Duration(2 * time.Second)
	cfg.Notification.WarnLong = config.Duration(2 * time.Second)
	cfg.Idle.NaturalBreaks = false
	cfg.Idle.PauseWhenBusy = true
	if modify != nil {
		modify(&cfg)
	}

	h := &testHarness{
		t:     t,
		clk:   clock.NewFake(start),
		cfg:   cfg,
		cfgCh: make(chan config.Config, 1),
		idle:  &fakeIdle{},
		busy:  &fakeBusy{},
	}
	h.sched = New(h.clk, cfg, h.cfgCh, h.idle, h.busy)
	h.stats = make(chan StatsEvent, 256)
	h.sched.SetStatsSink(func(ev StatsEvent) {
		select {
		case h.stats <- ev:
		default:
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.sched.Start(ctx)
	t.Cleanup(func() {
		cancel()
		h.sched.Stop()
	})
	// drain the initial EventScheduled
	h.drain()
	return h
}

// drain pulls all events currently buffered on the channel into h.events.
// It also waits briefly so the actor can react to clock advances and commands.
// The first wait is longer because the actor goroutine may not have been
// scheduled yet under -race on a loaded CI runner; once events start flowing,
// a shorter quiet period catches cascades (e.g. notify -> break -> tick).
func (h *testHarness) drain() {
	quiet := 250 * time.Millisecond
	for i := 0; i < 200; i++ {
		select {
		case ev := <-h.sched.Events():
			h.events = append(h.events, ev)
			quiet = 20 * time.Millisecond
		case <-time.After(quiet):
			return
		}
	}
}

// advance moves the fake clock forward and drains resulting events.
func (h *testHarness) advance(d time.Duration) {
	h.clk.Advance(d)
	h.drain()
}

// last returns the most recent event, or fails if there are none.
func (h *testHarness) last() Event {
	h.t.Helper()
	if len(h.events) == 0 {
		h.t.Fatal("no events captured")
	}
	return h.events[len(h.events)-1]
}

// kinds returns the EventKinds in order, useful for asserting sequences.
func (h *testHarness) kinds() []EventKind {
	out := make([]EventKind, len(h.events))
	for i, e := range h.events {
		out[i] = e.Kind
	}
	return out
}

func (h *testHarness) clearEvents() { h.events = nil }

// ---------- Tests ----------

func TestInitialScheduleIsShortBreak(t *testing.T) {
	h := newHarness(t)
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled", snap.Phase)
	}
	if snap.NextKind != BreakShort {
		t.Errorf("nextKind=%s, want short", snap.NextKind)
	}
	if snap.NextBreakAt.Sub(h.clk.Now()) != 10*time.Second {
		t.Errorf("nextBreakAt=%v, want +10s", snap.NextBreakAt.Sub(h.clk.Now()))
	}
}

func TestNotifyFiresBeforeBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(8 * time.Second) // notify at T-2s of 10s interval
	if h.last().Kind != EventNotify {
		t.Fatalf("expected EventNotify, got %s", h.last().Kind)
	}
	if h.last().SecondsUntil != 2 {
		t.Errorf("secondsUntil=%d, want 2", h.last().SecondsUntil)
	}
}

func TestBreakStartsAfterInterval(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second)
	// We should see notify + breakStart + initial tick
	saw := h.kinds()
	hasStart := false
	for _, k := range saw {
		if k == EventBreakStart {
			hasStart = true
			break
		}
	}
	if !hasStart {
		t.Fatalf("no breakStart in %v", saw)
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseOnBreak {
		t.Errorf("phase=%s, want on_break", snap.Phase)
	}
}

func TestBreakEndsNaturallyAfterDuration(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // start break
	h.clearEvents()
	h.advance(2 * time.Second) // duration is 2s
	saw := h.kinds()
	hasEnd := false
	for _, k := range saw {
		if k == EventBreakEnd {
			hasEnd = true
			break
		}
	}
	if !hasEnd {
		t.Fatalf("expected EventBreakEnd in %v", saw)
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled (next break already armed)", snap.Phase)
	}
	if snap.Stats.BreaksTaken != 1 {
		t.Errorf("BreaksTaken=%d, want 1", snap.Stats.BreaksTaken)
	}
}

func TestThirdShortPromotesToLong(t *testing.T) {
	h := newHarness(t)
	// Complete 3 short breaks (LongEvery=3). After the 3rd, next should be long.
	for i := 0; i < 3; i++ {
		h.advance(10 * time.Second) // break starts
		h.advance(2 * time.Second)  // break ends
	}
	snap := h.sched.Snapshot()
	if snap.NextKind != BreakLong {
		t.Errorf("after 3 shorts, NextKind=%s, want long", snap.NextKind)
	}
	if snap.Stats.BreaksTaken != 3 {
		t.Errorf("BreaksTaken=%d, want 3", snap.Stats.BreaksTaken)
	}
}

func TestLongBreakResetsCounter(t *testing.T) {
	h := newHarness(t)
	// 3 shorts to promote
	for i := 0; i < 3; i++ {
		h.advance(10 * time.Second)
		h.advance(2 * time.Second)
	}
	// Now run the long break (5s duration)
	h.advance(10 * time.Second)
	snap := h.sched.Snapshot()
	if snap.CurrentKind != BreakLong {
		t.Fatalf("on-break kind=%s, want long", snap.CurrentKind)
	}
	h.advance(5 * time.Second)
	snap = h.sched.Snapshot()
	if snap.NextKind != BreakShort {
		t.Errorf("after long, NextKind=%s, want short", snap.NextKind)
	}
	if snap.ShortsCompleted != 0 {
		t.Errorf("ShortsCompleted=%d, want 0", snap.ShortsCompleted)
	}
}

func TestSkipBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // start break
	h.clearEvents()
	h.sched.SkipBreak()
	h.drain()
	saw := h.kinds()
	hasSkip := false
	for _, k := range saw {
		if k == EventSkipped {
			hasSkip = true
		}
	}
	if !hasSkip {
		t.Fatalf("expected EventSkipped in %v", saw)
	}
	snap := h.sched.Snapshot()
	if snap.Stats.BreaksSkipped != 1 {
		t.Errorf("BreaksSkipped=%d, want 1", snap.Stats.BreaksSkipped)
	}
	if snap.Stats.BreaksTaken != 0 {
		t.Errorf("BreaksTaken=%d, want 0", snap.Stats.BreaksTaken)
	}
}

func TestPostponeFromScheduled(t *testing.T) {
	h := newHarness(t)
	h.sched.PostponeBreak() // postpone before break starts
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled", snap.Phase)
	}
	delta := snap.NextBreakAt.Sub(h.clk.Now())
	if delta != 3*time.Second {
		t.Errorf("postponed by %v, want 3s", delta)
	}
	if snap.Stats.BreaksPostponed != 1 {
		t.Errorf("BreaksPostponed=%d, want 1", snap.Stats.BreaksPostponed)
	}
}

func TestPostponeFromOnBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // start break
	h.sched.PostponeBreak()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled", snap.Phase)
	}
	if snap.Stats.BreaksPostponed != 1 {
		t.Errorf("BreaksPostponed=%d, want 1", snap.Stats.BreaksPostponed)
	}
}

func TestPauseEndsOngoingBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // on break
	h.sched.Pause()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhasePaused {
		t.Fatalf("phase=%s, want paused", snap.Phase)
	}
	if snap.PauseReason != PauseReasonManual {
		t.Errorf("pauseReason=%q, want manual", snap.PauseReason)
	}
	// Advancing time while paused should produce no new events
	h.clearEvents()
	h.advance(60 * time.Second)
	if len(h.events) > 0 {
		t.Errorf("events fired while paused: %v", h.kinds())
	}
}

func TestResumeReschedules(t *testing.T) {
	h := newHarness(t)
	h.sched.Pause()
	h.drain()
	h.sched.Resume()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled", snap.Phase)
	}
}

func TestTakeBreakNowFromIdle(t *testing.T) {
	h := newHarness(t)
	h.sched.TakeBreakNow()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseOnBreak {
		t.Errorf("phase=%s, want on_break", snap.Phase)
	}
	if snap.CurrentKind != BreakShort {
		t.Errorf("kind=%s, want short", snap.CurrentKind)
	}
}

func TestNaturalBreakSkipsScheduledBreak(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.NaturalBreaks = true
	h.cfgCh <- h.cfg
	h.drain()

	// Pretend the user has been idle for 30s
	h.idle.d = 30 * time.Second
	h.advance(10 * time.Second)
	saw := h.kinds()
	hasNatural := false
	hasStart := false
	for _, k := range saw {
		if k == EventNatural {
			hasNatural = true
		}
		if k == EventBreakStart {
			hasStart = true
		}
	}
	if !hasNatural {
		t.Errorf("expected EventNatural in %v", saw)
	}
	if hasStart {
		t.Errorf("expected NO EventBreakStart in %v (was satisfied by idle)", saw)
	}
	snap := h.sched.Snapshot()
	if snap.Stats.NaturalBreaks != 1 {
		t.Errorf("NaturalBreaks=%d, want 1", snap.Stats.NaturalBreaks)
	}
}

func TestConfigChangeReschedulesPendingBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(2 * time.Second) // 8s left
	// Change interval to something else
	h.cfg.Schedule.ShortInterval = config.Duration(20 * time.Second)
	h.cfgCh <- h.cfg
	h.drain()
	snap := h.sched.Snapshot()
	delta := snap.NextBreakAt.Sub(h.clk.Now())
	if delta != 20*time.Second {
		t.Errorf("after config change delta=%v, want 20s", delta)
	}
}

func TestResetReturnsToShortFromAnyState(t *testing.T) {
	h := newHarness(t)
	for i := 0; i < 2; i++ {
		h.advance(10 * time.Second)
		h.advance(2 * time.Second)
	}
	if got := h.sched.Snapshot().ShortsCompleted; got != 2 {
		t.Fatalf("setup: ShortsCompleted=%d, want 2", got)
	}
	h.sched.Reset()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.NextKind != BreakShort {
		t.Errorf("after reset NextKind=%s, want short", snap.NextKind)
	}
	if snap.ShortsCompleted != 0 {
		t.Errorf("after reset ShortsCompleted=%d, want 0", snap.ShortsCompleted)
	}
}

func TestEventBreakTickReportsCountdown(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // start break (2s duration)
	h.clearEvents()
	h.advance(time.Second)
	// Find a tick event with secondsLeft <= 1
	foundTick := false
	for _, e := range h.events {
		if e.Kind == EventBreakTick {
			foundTick = true
			if e.SecondsLeft < 0 || e.SecondsLeft > 2 {
				t.Errorf("secondsLeft=%d out of range", e.SecondsLeft)
			}
		}
	}
	if !foundTick {
		t.Errorf("expected at least one EventBreakTick in %v", h.kinds())
	}
}

func TestNotifyDisabledDoesNotEmitNotifyEvent(t *testing.T) {
	h := newHarness(t)
	h.cfg.Notification.Enabled = false
	h.cfgCh <- h.cfg
	h.drain()
	h.clearEvents()
	h.advance(10 * time.Second)
	for _, k := range h.kinds() {
		if k == EventNotify {
			t.Errorf("EventNotify fired despite notifications disabled: %v", h.kinds())
		}
	}
}

// ---------- Busy / auto-pause tests ----------

// hasKind reports whether the captured event stream contains the given
// event kind.
func (h *testHarness) hasKind(k EventKind) bool {
	for _, e := range h.events {
		if e.Kind == k {
			return true
		}
	}
	return false
}

func TestBusySignalAutoPausesScheduledBreak(t *testing.T) {
	h := newHarness(t)
	// User starts a meeting before the break interval elapses.
	h.busy.set(true, "in a meeting")

	// The busy poll fires every 5s. Advance enough to trigger a poll.
	h.advance(BusyPollInterval + time.Second)

	if !h.hasKind(EventAutoPaused) {
		t.Fatalf("expected EventAutoPaused in %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseAutoPaused {
		t.Errorf("phase=%s, want auto_paused", snap.Phase)
	}
	if snap.AutoPauseReason != "in a meeting" {
		t.Errorf("autoPauseReason=%q, want %q", snap.AutoPauseReason, "in a meeting")
	}
	if snap.PauseReason != PauseReasonMicrophone {
		t.Errorf("pauseReason=%q, want microphone", snap.PauseReason)
	}
}

func TestBusySignalDoesNotFireBreakWhilePaused(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "")
	h.advance(BusyPollInterval + time.Second) // enter auto-pause
	h.clearEvents()

	// Advance well past when the break would have fired.
	h.advance(60 * time.Second)
	if h.hasKind(EventBreakStart) {
		t.Errorf("break fired during auto-pause: %v", h.kinds())
	}
}

func TestBusyClearedResumesWithRemainingTime(t *testing.T) {
	// This test verifies the *invariant* that auto-pause preserves the
	// remaining time on the countdown. Exact numbers depend on when the
	// busy poll happens relative to the break interval; we just assert
	// the resume time is meaningfully shorter than a full interval but
	// non-trivial.
	h := newHarness(t)
	// Get well into the interval before triggering busy.
	h.advance(2 * time.Second) // 8s remaining of 10s
	h.busy.set(true, "")
	// Trigger the busy poll (next fires at the next BusyPollInterval
	// boundary). Some interval has elapsed since the actor saw the start.
	h.advance(BusyPollInterval)
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("expected auto-paused after busy poll, got %s",
			h.sched.Snapshot().Phase)
	}

	// Stay busy for a long time; no break should fire.
	h.advance(60 * time.Second)
	if h.hasKind(EventBreakStart) {
		t.Errorf("break fired during long busy stretch: %v", h.kinds())
	}

	// Clear busy; the next busy poll should auto-resume.
	h.busy.set(false, "")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)
	if !h.hasKind(EventAutoResume) {
		t.Fatalf("expected EventAutoResume in %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Fatalf("phase=%s, want scheduled", snap.Phase)
	}
	if snap.PauseReason != PauseReasonNone || snap.AutoPauseReason != "" {
		t.Errorf("after resume pauseReason=%q autoPauseReason=%q, want cleared", snap.PauseReason, snap.AutoPauseReason)
	}
	// The remaining time should be POSITIVE and SHORTER than a fresh
	// full-interval (10s). We don't assert the exact value because it
	// depends on FakeClock's batch-firing semantics relative to the
	// actor goroutine's scheduling.
	delta := snap.NextBreakAt.Sub(h.clk.Now())
	if delta <= 0 {
		t.Errorf("after resume, time-to-break=%v, want > 0", delta)
	}
	if delta >= h.cfg.Schedule.ShortInterval.AsDuration() {
		t.Errorf("after resume, time-to-break=%v, should be less than full interval %v",
			delta, h.cfg.Schedule.ShortInterval.AsDuration())
	}
}

func TestManualPauseOverridesAutoPause(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "")
	h.advance(BusyPollInterval + time.Second) // enter auto-pause
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused")
	}

	h.sched.Pause()
	h.drain()
	if snap := h.sched.Snapshot(); snap.Phase != PhasePaused || snap.PauseReason != PauseReasonManual {
		t.Errorf("after manual pause phase=%s reason=%q, want paused/manual", snap.Phase, snap.PauseReason)
	}

	// Now clear busy; manual pause should remain — no auto-resume.
	h.busy.set(false, "")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)
	if h.hasKind(EventAutoResume) {
		t.Errorf("EventAutoResume fired despite manual pause")
	}
	if h.sched.Snapshot().Phase != PhasePaused {
		t.Errorf("phase changed away from manual pause: %s", h.sched.Snapshot().Phase)
	}
}

func TestTakeBreakNowOverridesAutoPause(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "")
	h.advance(BusyPollInterval + time.Second)
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused")
	}

	h.sched.TakeBreakNow()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseOnBreak {
		t.Errorf("phase=%s, want on_break", snap.Phase)
	}
	if snap.PauseReason != PauseReasonNone {
		t.Errorf("pauseReason=%q, want empty while on break", snap.PauseReason)
	}
}

func TestBusyDisabledInConfigSkipsAutoPause(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.PauseWhenBusy = false
	h.cfgCh <- h.cfg
	h.drain()

	h.busy.set(true, "")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)
	if h.hasKind(EventAutoPaused) {
		t.Errorf("EventAutoPaused fired despite PauseWhenBusy=false")
	}
}

func TestConfigDisableBusyExitsAutoPause(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "")
	h.advance(BusyPollInterval + time.Second)
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused")
	}

	h.cfg.Idle.PauseWhenBusy = false
	h.cfgCh <- h.cfg
	h.drain()

	snap := h.sched.Snapshot()
	if snap.Phase == PhaseAutoPaused {
		t.Errorf("still auto-paused after PauseWhenBusy disabled")
	}
	if snap.PauseReason != PauseReasonNone {
		t.Errorf("pauseReason=%q, want cleared after config resume", snap.PauseReason)
	}
}

func TestBusyReasonChangeUpdatesLabel(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "in a meeting")
	h.advance(BusyPollInterval + time.Second)
	if got := h.sched.Snapshot().AutoPauseReason; got != "in a meeting" {
		t.Fatalf("initial label=%q", got)
	}
	if got := h.sched.Snapshot().PauseReason; got != PauseReasonMicrophone {
		t.Fatalf("initial pauseReason=%q, want microphone", got)
	}

	h.busy.set(true, "media playing")
	h.advance(BusyPollInterval + time.Second)
	snap := h.sched.Snapshot()
	if snap.AutoPauseReason != "media playing" {
		t.Errorf("after change, label=%q, want media playing", snap.AutoPauseReason)
	}
	if snap.PauseReason != PauseReasonMedia {
		t.Errorf("after change, pauseReason=%q, want media", snap.PauseReason)
	}

	h.busy.set(true, "in call · media")
	h.advance(BusyPollInterval + time.Second)
	if got := h.sched.Snapshot().PauseReason; got != PauseReasonMicrophoneAndMedia {
		t.Errorf("after combined change, pauseReason=%q, want microphone_media", got)
	}
}

func TestTypedPauseReasonForUnknownBusyLabelFallsBackToBusy(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "screen sharing")
	h.advance(BusyPollInterval + time.Second)
	snap := h.sched.Snapshot()
	if snap.PauseReason != PauseReasonBusy {
		t.Errorf("pauseReason=%q, want busy", snap.PauseReason)
	}
	if snap.AutoPauseReason != "screen sharing" {
		t.Errorf("autoPauseReason=%q, want screen sharing", snap.AutoPauseReason)
	}
}

func TestManualPauseClearsAndReplacesAutoPauseReason(t *testing.T) {
	h := newHarness(t)
	h.busy.set(true, "media playing")
	h.advance(BusyPollInterval + time.Second)
	if got := h.sched.Snapshot().PauseReason; got != PauseReasonMedia {
		t.Fatalf("setup pauseReason=%q, want media", got)
	}
	h.sched.Pause()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.PauseReason != PauseReasonManual {
		t.Errorf("pauseReason=%q, want manual", snap.PauseReason)
	}
	if snap.AutoPauseReason != "" {
		t.Errorf("autoPauseReason=%q, want cleared on manual pause", snap.AutoPauseReason)
	}
}

// ---------- Working-hours tests ----------

// whConfig enables a Mon–Fri 09:00–17:00 working window.
func whConfig(c *config.Config) {
	c.WorkingHours.Enabled = true
	c.WorkingHours.Days = [7]bool{false, true, true, true, true, true, false}
	c.WorkingHours.StartMinute = 9 * 60
	c.WorkingHours.EndMinute = 17 * 60
}

func TestWorkingHoursInsideWindowSchedulesNormally(t *testing.T) {
	// Wednesday 2025-06-04 10:00 local — inside the window.
	start := time.Date(2025, 6, 4, 10, 0, 0, 0, time.Local)
	h := newHarnessAt(t, start, whConfig)
	snap := h.sched.Snapshot()
	if delta := snap.NextBreakAt.Sub(h.clk.Now()); delta != 10*time.Second {
		t.Errorf("next break in %v, want 10s (normal interval inside working hours)", delta)
	}
}

func TestWorkingHoursDefersBreakOutsideWindow(t *testing.T) {
	// Wednesday 2025-06-04 22:00 local — outside the window.
	start := time.Date(2025, 6, 4, 22, 0, 0, 0, time.Local)
	h := newHarnessAt(t, start, whConfig)
	snap := h.sched.Snapshot()
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	if !snap.NextBreakAt.Equal(want) {
		t.Errorf("nextBreakAt=%v, want %v (next working-window start)", snap.NextBreakAt, want)
	}
}

func TestWorkingHoursPushesBreakLandingOutsideWindow(t *testing.T) {
	// Wednesday 16:59:55 — the 10s interval would land at 17:00:05, one
	// tick past the window end. Expect deferral to Thursday 09:00.
	start := time.Date(2025, 6, 4, 16, 59, 55, 0, time.Local)
	h := newHarnessAt(t, start, whConfig)
	snap := h.sched.Snapshot()
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	if !snap.NextBreakAt.Equal(want) {
		t.Errorf("nextBreakAt=%v, want %v", snap.NextBreakAt, want)
	}
}

func TestWorkingHoursNoBreakFiresOutsideWindow(t *testing.T) {
	start := time.Date(2025, 6, 4, 22, 0, 0, 0, time.Local)
	h := newHarnessAt(t, start, whConfig)
	h.clearEvents()
	h.advance(4 * time.Hour) // deep into the night — nothing should fire
	if h.hasKind(EventBreakStart) {
		t.Errorf("break fired outside working hours: %v", h.kinds())
	}
}

// ---------- Idle auto-pause tests ----------

func TestIdlePausesCountdown(t *testing.T) {
	h := newHarness(t)
	h.idle.d = 3 * time.Minute // >= IdleThreshold (2m default)
	h.advance(BusyPollInterval + time.Second)

	if !h.hasKind(EventAutoPaused) {
		t.Fatalf("expected EventAutoPaused in %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseAutoPaused {
		t.Errorf("phase=%s, want auto_paused", snap.Phase)
	}
	if snap.AutoPauseReason != "away" {
		t.Errorf("autoPauseReason=%q, want %q", snap.AutoPauseReason, "away")
	}
	if snap.PauseReason != PauseReasonIdle {
		t.Errorf("pauseReason=%q, want idle", snap.PauseReason)
	}
}

func TestIdleResumeKeepsRemainingTime(t *testing.T) {
	h := newHarness(t)
	h.advance(2 * time.Second) // 8s left of the interval
	h.idle.d = 3 * time.Minute
	h.advance(BusyPollInterval) // poll pauses the countdown
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused")
	}

	h.idle.d = 0 // user returns
	h.clearEvents()
	h.advance(BusyPollInterval) // next poll resumes

	if !h.hasKind(EventAutoResume) {
		t.Fatalf("expected EventAutoResume in %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Fatalf("phase=%s, want scheduled", snap.Phase)
	}
	delta := snap.NextBreakAt.Sub(h.clk.Now())
	if delta <= 0 || delta >= h.cfg.Schedule.ShortInterval.AsDuration() {
		t.Errorf("after idle-resume, time-to-break=%v, want (0, full interval)", delta)
	}
}

func TestIdleAwayLongEnoughCreditsNaturalBreak(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.NaturalBreaks = true
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 3 * time.Minute
	h.advance(BusyPollInterval + time.Second) // pause as "away"
	h.idle.d = 0                              // user returns
	h.clearEvents()
	h.advance(BusyPollInterval)

	if !h.hasKind(EventNatural) {
		t.Fatalf("expected EventNatural (away time covers the break) in %v", h.kinds())
	}
	if h.hasKind(EventBreakStart) {
		t.Errorf("break started despite away-time credit: %v", h.kinds())
	}
	if got := h.sched.Snapshot().Stats.NaturalBreaks; got != 1 {
		t.Errorf("NaturalBreaks=%d, want 1", got)
	}
}

func TestIdlePauseDisabledKeepsCounting(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.PauseWhenIdle = false
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 3 * time.Minute
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)
	if h.hasKind(EventAutoPaused) {
		t.Errorf("EventAutoPaused fired despite PauseWhenIdle=false")
	}
}

func TestAutoPauseSettlesAfterWorkingHoursEnd(t *testing.T) {
	// Wednesday 16:59:50 — busy pause starts inside the window but the
	// signal clears only after closing time. The scheduler must settle the
	// pause and defer the next break to Thursday 09:00, not stay
	// auto-paused until the next window.
	start := time.Date(2025, 6, 4, 16, 59, 50, 0, time.Local)
	h := newHarnessAt(t, start, whConfig)

	h.busy.set(true, "in a meeting")
	h.advance(BusyPollInterval)
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused, got %s", h.sched.Snapshot().Phase)
	}

	h.busy.set(false, "")
	h.clearEvents()
	h.advance(BusyPollInterval) // now past 17:00

	if !h.hasKind(EventAutoResume) {
		t.Fatalf("expected EventAutoResume after busy cleared post-closing, got %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Fatalf("phase=%s, want scheduled", snap.Phase)
	}
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	if !snap.NextBreakAt.Equal(want) {
		t.Errorf("nextBreakAt=%v, want %v", snap.NextBreakAt, want)
	}
}

func TestIdlePauseConvertsToBusyPause(t *testing.T) {
	h := newHarness(t)
	h.idle.d = 3 * time.Minute
	h.advance(BusyPollInterval) // idle-pause kicks in
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseAutoPaused || snap.AutoPauseReason != "away" {
		t.Fatalf("setup: phase=%s reason=%q, want away idle-pause", snap.Phase, snap.AutoPauseReason)
	}

	// User returns but is immediately in a meeting.
	h.idle.d = 0
	h.busy.set(true, "in a meeting")
	h.clearEvents()
	h.advance(BusyPollInterval)

	snap = h.sched.Snapshot()
	if snap.Phase != PhaseAutoPaused {
		t.Fatalf("phase=%s, want still auto-paused (converted to busy)", snap.Phase)
	}
	if snap.AutoPauseReason != "in a meeting" {
		t.Errorf("reason=%q, want converted busy label", snap.AutoPauseReason)
	}
	if snap.PauseReason != PauseReasonMicrophone {
		t.Errorf("pauseReason=%q, want microphone after conversion", snap.PauseReason)
	}
	if h.hasKind(EventAutoResume) {
		t.Errorf("resumed mid-conversion: %v", h.kinds())
	}

	// Meeting ends; countdown resumes.
	h.busy.set(false, "")
	h.clearEvents()
	h.advance(BusyPollInterval)
	if !h.hasKind(EventAutoResume) {
		t.Fatalf("expected EventAutoResume after meeting ended, got %v", h.kinds())
	}
	if got := h.sched.Snapshot().Phase; got != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled", got)
	}
}

// ---------- Misc regression tests ----------

func TestManualPauseSurvivesManualBreak(t *testing.T) {
	h := newHarness(t)
	h.sched.Pause()
	h.drain()
	h.sched.TakeBreakNow()
	h.drain()
	if got := h.sched.Snapshot().Phase; got != PhaseOnBreak {
		t.Fatalf("phase=%s, want on_break", got)
	}

	h.clearEvents()
	h.advance(2 * time.Second) // let the break finish

	snap := h.sched.Snapshot()
	if snap.Phase != PhasePaused {
		t.Errorf("phase=%s, want paused (manual pause must survive a manual break)", snap.Phase)
	}
	if !h.hasKind(EventPaused) {
		t.Errorf("expected EventPaused in %v", h.kinds())
	}

	// And the schedule must stay dormant afterwards.
	h.clearEvents()
	h.advance(60 * time.Second)
	if h.hasKind(EventBreakStart) {
		t.Errorf("break fired after manually-paused manual break: %v", h.kinds())
	}
	if got := h.sched.Snapshot().Phase; got != PhasePaused {
		t.Errorf("phase drifted to %s, want paused", got)
	}
}

func TestSnapshotReportsShortsUntilLong(t *testing.T) {
	h := newHarness(t)
	if got := h.sched.Snapshot().ShortsUntilLong; got != 3 {
		t.Errorf("initial ShortsUntilLong=%d, want 3", got)
	}
	h.advance(10 * time.Second) // break starts
	h.advance(2 * time.Second)  // break ends
	if got := h.sched.Snapshot().ShortsUntilLong; got != 2 {
		t.Errorf("after one short, ShortsUntilLong=%d, want 2", got)
	}
}

// ---------- Working-hours / reset regression tests ----------

func TestNextBreakAtDefersOutsideWindow(t *testing.T) {
	h := newHarnessAt(t, time.Date(2025, 6, 4, 16, 59, 58, 0, time.Local), whConfig)
	now := h.clk.Now()
	got := h.sched.nextBreakAt(now, 3*time.Second)
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Errorf("nextBreakAt=%v, want %v (deferred past closing)", got, want)
	}

	inside := time.Date(2025, 6, 4, 10, 0, 0, 0, time.Local)
	if got := h.sched.nextBreakAt(inside, 3*time.Second); !got.Equal(inside.Add(3 * time.Second)) {
		t.Errorf("inside window nextBreakAt=%v, want %v", got, inside.Add(3*time.Second))
	}
}

func TestPostponeBreakForCustomDuration(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // short break starts
	h.clearEvents()

	h.sched.PostponeBreakFor(7 * time.Second)
	h.drain()

	snap := h.sched.Snapshot()
	if snap.Phase != PhaseScheduled {
		t.Fatalf("phase=%s, want scheduled", snap.Phase)
	}
	if got := snap.NextBreakAt.Sub(h.clk.Now()); got != 7*time.Second {
		t.Errorf("custom postpone=%v, want 7s", got)
	}
	if snap.Stats.BreaksPostponed != 1 {
		t.Errorf("BreaksPostponed=%d, want 1", snap.Stats.BreaksPostponed)
	}
}

func TestPostponeHonorsWorkingHours(t *testing.T) {
	h := newHarnessAt(t, time.Date(2025, 6, 4, 22, 0, 0, 0, time.Local), whConfig)
	h.sched.PostponeBreak()
	h.drain()
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	snap := h.sched.Snapshot()
	if !snap.NextBreakAt.Equal(want) {
		t.Errorf("after postpone nextBreakAt=%v, want %v", snap.NextBreakAt, want)
	}
	if snap.Stats.BreaksPostponed != 1 {
		t.Errorf("BreaksPostponed=%d, want 1", snap.Stats.BreaksPostponed)
	}
}

func TestPostponeDefersWhenLandingOutsideWindow(t *testing.T) {
	// 16:59:58 + 3s postpone would land at 17:00:01, after closing.
	h := newHarnessAt(t, time.Date(2025, 6, 4, 16, 59, 58, 0, time.Local), whConfig)
	h.sched.PostponeBreak()
	h.drain()
	want := time.Date(2025, 6, 5, 9, 0, 0, 0, time.Local)
	if got := h.sched.Snapshot().NextBreakAt; !got.Equal(want) {
		t.Errorf("after postpone nextBreakAt=%v, want %v", got, want)
	}
}

func TestPostponeWhileManuallyPausedIsNoOp(t *testing.T) {
	h := newHarness(t)
	h.sched.Pause()
	h.drain()
	h.sched.PostponeBreak()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.Phase != PhasePaused {
		t.Errorf("phase=%s, want paused (postpone must not re-arm)", snap.Phase)
	}
	if snap.Stats.BreaksPostponed != 0 {
		t.Errorf("BreaksPostponed=%d, want 0", snap.Stats.BreaksPostponed)
	}
	h.clearEvents()
	h.advance(60 * time.Second)
	if h.hasKind(EventBreakStart) {
		t.Errorf("break fired while manually paused: %v", h.kinds())
	}
}

func TestResetClearsAutoPauseState(t *testing.T) {
	h := newHarness(t)
	h.idle.d = 3 * time.Minute
	h.advance(BusyPollInterval) // idle auto-pause
	if h.sched.Snapshot().Phase != PhaseAutoPaused {
		t.Fatalf("setup: expected auto-paused, got %s", h.sched.Snapshot().Phase)
	}
	h.sched.Reset()
	h.drain()
	snap := h.sched.Snapshot()
	if snap.AutoPauseReason != "" {
		t.Errorf("AutoPauseReason=%q, want empty after reset", snap.AutoPauseReason)
	}
	if snap.PauseReason != PauseReasonNone {
		t.Errorf("PauseReason=%q, want empty after reset", snap.PauseReason)
	}
	if snap.Phase != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled after reset", snap.Phase)
	}
}

func TestResetFromOnBreakEmitsResetEvent(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // break starts
	if h.sched.Snapshot().Phase != PhaseOnBreak {
		t.Fatalf("setup: expected on break, got %s", h.sched.Snapshot().Phase)
	}
	h.clearEvents()
	h.sched.Reset()
	h.drain()
	var reset *Event
	for i := range h.events {
		if h.events[i].Kind == EventReset {
			reset = &h.events[i]
			break
		}
	}
	if reset == nil {
		t.Fatalf("expected EventReset in %v", h.kinds())
	}
	if reset.BreakKind != BreakShort {
		t.Errorf("EventReset BreakKind=%q, want %q (interrupted break)", reset.BreakKind, BreakShort)
	}
	if got := h.sched.Snapshot().Phase; got != PhaseScheduled {
		t.Errorf("phase=%s, want scheduled after reset", got)
	}
}

func TestResetFromScheduledHasNoBreakKind(t *testing.T) {
	h := newHarness(t)
	h.clearEvents()
	h.sched.Reset()
	h.drain()
	for _, e := range h.events {
		if e.Kind == EventReset && e.BreakKind != "" {
			t.Errorf("EventReset BreakKind=%q, want empty when not on break", e.BreakKind)
		}
	}
}

// ---------- Idle vs media regression tests ----------

// Media playing must never count as rest: with PauseWhenBusy disabled (so no
// auto-pause preempts the break), a break firing while idle AND busy must
// start normally instead of being credited as a natural break.
func TestNaturalBreakNotCreditedWhenBusy(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.NaturalBreaks = true
	h.cfg.Idle.PauseWhenBusy = false
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 30 * time.Second
	h.busy.set(true, "media playing")
	h.clearEvents()
	h.advance(10 * time.Second) // break interval elapses

	if h.hasKind(EventNatural) {
		t.Errorf("EventNatural credited despite media playing: %v", h.kinds())
	}
	if !h.hasKind(EventBreakStart) {
		t.Errorf("expected EventBreakStart (not a natural credit) in %v", h.kinds())
	}
	if got := h.sched.Snapshot().Stats.NaturalBreaks; got != 0 {
		t.Errorf("NaturalBreaks=%d, want 0 while busy", got)
	}
}

// Away time covered by media playback must not be credited on resume: user
// goes away (idle-pause), media starts while away, user returns straight
// into playback — the pause converts to busy instead of crediting natural.
func TestIdleAwayWithMediaDoesNotCreditNatural(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.NaturalBreaks = true
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 3 * time.Minute
	h.advance(BusyPollInterval + time.Second) // idle auto-pause as "away"
	if got := h.sched.Snapshot().AutoPauseReason; got != "away" {
		t.Fatalf("setup: reason=%q, want away", got)
	}

	// Media starts while away; user returns straight into playback.
	h.busy.set(true, "media playing")
	h.idle.d = 0
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)

	if h.hasKind(EventNatural) {
		t.Errorf("EventNatural credited despite media playing on return: %v", h.kinds())
	}
	snap := h.sched.Snapshot()
	if snap.Phase != PhaseAutoPaused {
		t.Fatalf("phase=%s, want auto-paused (converted to busy)", snap.Phase)
	}
	if snap.AutoPauseReason != "media playing" {
		t.Errorf("reason=%q, want media playing", snap.AutoPauseReason)
	}
	if got := snap.Stats.NaturalBreaks; got != 0 {
		t.Errorf("NaturalBreaks=%d, want 0", got)
	}

	// Playback ends; countdown resumes with no natural credit either.
	h.busy.set(false, "")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)
	if h.hasKind(EventNatural) {
		t.Errorf("EventNatural credited after busy cleared: %v", h.kinds())
	}
	if got := h.sched.Snapshot().Stats.NaturalBreaks; got != 0 {
		t.Errorf("NaturalBreaks=%d, want 0", got)
	}
}

// ---------- Media-counts-as-activity tests ----------

// With PauseWhenBusy off and MediaCountsAsActivity on, media playback must
// neither busy-pause nor idle-pause the countdown: a movie with no input
// keeps the schedule running and the break fires normally.
func TestMediaCountsAsActivityKeepsCountdownRunning(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.PauseWhenBusy = false
	h.cfg.Idle.MediaCountsAsActivity = true
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 3 * time.Minute // no input for 3m...
	h.busy.set(true, "media playing")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)

	if h.hasKind(EventAutoPaused) {
		t.Fatalf("idle-paused despite media playing: %v", h.kinds())
	}
	if got := h.sched.Snapshot().Phase; got != PhaseScheduled {
		t.Fatalf("phase=%s, want scheduled (countdown keeps running)", got)
	}

	// Let the break interval elapse: the break must start, not be credited
	// as natural and not be paused.
	h.clearEvents()
	h.advance(10 * time.Second)
	if h.hasKind(EventAutoPaused) {
		t.Errorf("auto-paused during media: %v", h.kinds())
	}
	if h.hasKind(EventNatural) {
		t.Errorf("EventNatural credited despite media playing: %v", h.kinds())
	}
	if !h.hasKind(EventBreakStart) {
		t.Errorf("expected EventBreakStart during media in %v", h.kinds())
	}
}

// Opting out of MediaCountsAsActivity preserves the legacy behavior: media
// with no input still idle-pauses as "away" when busy-pausing is off.
func TestMediaCountsAsActivityOffPreservesIdlePause(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.PauseWhenBusy = false
	h.cfg.Idle.MediaCountsAsActivity = false
	h.cfgCh <- h.cfg
	h.drain()

	h.idle.d = 3 * time.Minute
	h.busy.set(true, "media playing")
	h.clearEvents()
	h.advance(BusyPollInterval + time.Second)

	if !h.hasKind(EventAutoPaused) {
		t.Fatalf("expected EventAutoPaused (legacy away pause) in %v", h.kinds())
	}
	if got := h.sched.Snapshot().AutoPauseReason; got != "away" {
		t.Errorf("reason=%q, want away", got)
	}
}

// ---------- Persisted stats sink tests ----------

func (h *testHarness) drainStats() []StatsEvent {
	var out []StatsEvent
	for {
		select {
		case ev := <-h.stats:
			out = append(out, ev)
		default:
			return out
		}
	}
}

func TestStatsSinkReportsTakenBreak(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // break starts
	h.advance(2 * time.Second)  // break ends naturally

	events := h.drainStats()
	if len(events) != 1 {
		t.Fatalf("stats events=%v, want exactly 1", events)
	}
	ev := events[0]
	if ev.Kind != StatsTaken {
		t.Errorf("kind=%s, want %s", ev.Kind, StatsTaken)
	}
	if ev.BreakKind != BreakShort {
		t.Errorf("breakKind=%s, want short", ev.BreakKind)
	}
	if ev.DurationSeconds != 2 {
		t.Errorf("durationSeconds=%d, want 2", ev.DurationSeconds)
	}
	if !ev.At.Equal(h.clk.Now()) {
		t.Errorf("at=%v, want clock now %v", ev.At, h.clk.Now())
	}
}

func TestStatsSinkReportsSkip(t *testing.T) {
	h := newHarness(t)
	h.advance(10 * time.Second) // break starts
	h.sched.SkipBreak()
	h.drain()

	events := h.drainStats()
	if len(events) != 1 || events[0].Kind != StatsSkipped {
		t.Fatalf("stats events=%v, want one skipped", events)
	}
	if events[0].BreakKind != BreakShort {
		t.Errorf("breakKind=%s, want short", events[0].BreakKind)
	}
	if events[0].DurationSeconds != 0 {
		t.Errorf("durationSeconds=%d, want 0", events[0].DurationSeconds)
	}
}

func TestStatsSinkReportsPostpone(t *testing.T) {
	h := newHarness(t)
	h.advance(5 * time.Second)
	h.sched.PostponeBreak()
	h.drain()

	events := h.drainStats()
	if len(events) != 1 || events[0].Kind != StatsPostponed {
		t.Fatalf("stats events=%v, want one postponed", events)
	}
	if events[0].BreakKind != BreakShort {
		t.Errorf("breakKind=%s, want short", events[0].BreakKind)
	}
}

func TestStatsSinkReportsNaturalBreak(t *testing.T) {
	h := newHarness(t)
	h.cfg.Idle.NaturalBreaks = true
	h.cfgCh <- h.cfg
	h.drain()
	h.idle.d = 5 * time.Second

	h.advance(10 * time.Second) // break time arrives while user is away

	events := h.drainStats()
	if len(events) != 1 || events[0].Kind != StatsNatural {
		t.Fatalf("stats events=%v, want one natural", events)
	}
	if events[0].BreakKind != BreakShort {
		t.Errorf("breakKind=%s, want short", events[0].BreakKind)
	}
	if events[0].DurationSeconds != 2 {
		t.Errorf("durationSeconds=%d, want 2 (short break duration)", events[0].DurationSeconds)
	}
}
