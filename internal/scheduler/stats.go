package scheduler

import "time"

// StatsKind identifies a persisted stats event emitted by the scheduler.
type StatsKind string

const (
	StatsTaken     StatsKind = "taken"
	StatsSkipped   StatsKind = "skipped"
	StatsPostponed StatsKind = "postponed"
	StatsNatural   StatsKind = "natural"
)

// StatsEvent is a single break-activity event for durable history. It is
// emitted from the actor goroutine, so StatsSink implementations must be
// non-blocking (for example, enqueue onto a buffered channel).
type StatsEvent struct {
	At              time.Time `json:"at"`
	Kind            StatsKind `json:"kind"`
	BreakKind       BreakKind `json:"breakKind,omitempty"`
	DurationSeconds int       `json:"durationSeconds,omitempty"`
}

// StatsSink receives break activity for persistence. Calls happen on the
// scheduler actor goroutine; sinks must not block.
type StatsSink func(StatsEvent)

// SetStatsSink installs a sink for break-activity events. It must be called
// before Start; the sink is only read by the actor goroutine.
func (s *Scheduler) SetStatsSink(sink StatsSink) { s.statsSink = sink }

// emitStats notifies the sink, if any. Duration is the nominal break length.
func (s *Scheduler) emitStats(kind StatsKind, breakKind BreakKind, dur time.Duration) {
	if s.statsSink == nil {
		return
	}
	s.statsSink(StatsEvent{
		At:              s.clk.Now(),
		Kind:            kind,
		BreakKind:       breakKind,
		DurationSeconds: int(dur.Seconds()),
	})
}
