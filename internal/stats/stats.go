// Package stats persists break activity as an append-only ndjson log and
// exposes daily aggregates for the dashboard. Everything stays local under
// the user's Ruhzeit data directory — there is no telemetry or network use.
package stats

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"ruhzeit/internal/clock"
	"ruhzeit/internal/config"
)

// Kind identifies what happened to a scheduled break.
type Kind string

const (
	// KindTaken means the user completed (or ended) a break.
	KindTaken Kind = "taken"
	// KindSkipped means the user skipped the break.
	KindSkipped Kind = "skipped"
	// KindPostponed means the user postponed the break.
	KindPostponed Kind = "postponed"
	// KindNatural means idle away-time was credited as a break.
	KindNatural Kind = "natural"
)

func (k Kind) valid() bool {
	switch k {
	case KindTaken, KindSkipped, KindPostponed, KindNatural:
		return true
	default:
		return false
	}
}

// Event is one line in stats.ndjson.
type Event struct {
	At              time.Time `json:"at"`
	Kind            Kind      `json:"kind"`
	BreakKind       string    `json:"breakKind,omitempty"`
	DurationSeconds int       `json:"durationSeconds,omitempty"`
}

// Day is the aggregate for one local calendar date (YYYY-MM-DD).
type Day struct {
	Date         string `json:"date"`
	Taken        int    `json:"taken"`
	Skipped      int    `json:"skipped"`
	Postponed    int    `json:"postponed"`
	Natural      int    `json:"natural"`
	BreakSeconds int    `json:"breakSeconds"`
}

// Store owns the on-disk ndjson log and an in-memory daily rollup. It is
// safe for concurrent use.
type Store struct {
	path string
	clk  clock.Clock

	mu           sync.Mutex
	days         map[string]*Day
	closed       bool
	needsNewline bool
}

// Open loads the stats log at path, creating an empty store when the file
// does not exist yet. Malformed lines (for example a partially written
// trailing line after a crash) are ignored rather than failing the load.
// On a read error the returned store is still usable and the error is
// informational.
func Open(path string, clk clock.Clock) (*Store, error) {
	if clk == nil {
		clk = clock.New()
	}
	s := &Store{
		path: path,
		clk:  clk,
		days: make(map[string]*Day),
	}

	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return s, nil
	case err != nil:
		return s, fmt.Errorf("read stats (starting empty): %w", err)
	}

	if len(data) > 0 && data[len(data)-1] != '\n' {
		s.needsNewline = true
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		var ev Event
		if err := json.Unmarshal(trimmed, &ev); err != nil {
			continue
		}
		if !ev.Kind.valid() || ev.At.IsZero() {
			continue
		}
		s.apply(ev)
	}
	return s, nil
}

// DefaultPath returns the canonical stats log location next to config.json.
func DefaultPath() (string, error) {
	cfgPath, err := config.DefaultPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(cfgPath), "stats.ndjson"), nil
}

// Record validates and appends one event, then updates the in-memory
// rollup. If At is zero the store's clock is used. The event is persisted
// before the rollup is updated so a failed write never hides a mismatch.
func (s *Store) Record(ev Event) error {
	if !ev.Kind.valid() {
		return fmt.Errorf("stats: invalid event kind %q", ev.Kind)
	}
	if ev.At.IsZero() {
		ev.At = s.clk.Now()
	}
	ev.At = ev.At.In(time.Local)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("stats: store is closed")
	}
	if err := s.appendLocked(ev); err != nil {
		return err
	}
	s.apply(ev)
	return nil
}

// History returns the last `days` local calendar days ending today,
// oldest first, with zero-filled days for dates with no activity.
func (s *Store) History(days int) []Day {
	if days < 1 {
		days = 1
	}
	if days > 366 {
		days = 366
	}

	now := s.clk.Now().In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Day, 0, days)
	for i := days - 1; i >= 0; i-- {
		date := today.AddDate(0, 0, -i).Format("2006-01-02")
		if day, ok := s.days[date]; ok {
			out = append(out, *day)
		} else {
			out = append(out, Day{Date: date})
		}
	}
	return out
}

// Close prevents further writes. It is idempotent.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *Store) apply(ev Event) {
	date := ev.At.In(time.Local).Format("2006-01-02")
	day := s.days[date]
	if day == nil {
		day = &Day{Date: date}
		s.days[date] = day
	}
	switch ev.Kind {
	case KindTaken:
		day.Taken++
		if ev.DurationSeconds > 0 {
			day.BreakSeconds += ev.DurationSeconds
		}
	case KindSkipped:
		day.Skipped++
	case KindPostponed:
		day.Postponed++
	case KindNatural:
		day.Natural++
	}
}

func (s *Store) appendLocked(ev Event) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("mkdir stats: %w", err)
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal stats event: %w", err)
	}

	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open stats: %w", err)
	}

	buf := make([]byte, 0, len(line)+2)
	if s.needsNewline {
		// The previous write was truncated mid-line; start a fresh line so
		// this record stays parseable while the corrupt one is ignored.
		buf = append(buf, '\n')
	}
	buf = append(buf, line...)
	buf = append(buf, '\n')

	n, werr := f.Write(buf)
	cerr := f.Close()
	if werr != nil || n != len(buf) {
		s.needsNewline = true
		if werr == nil {
			werr = io.ErrShortWrite
		}
		return fmt.Errorf("append stats: %w", werr)
	}
	if cerr != nil {
		return fmt.Errorf("close stats: %w", cerr)
	}
	s.needsNewline = false
	return nil
}
