package stats

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ruhzeit/internal/clock"
)

func localDate(y int, m time.Month, d, hour, min int) time.Time {
	return time.Date(y, m, d, hour, min, 0, 0, time.Local)
}

func TestRecordPersistsAndReloads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.ndjson")
	clk := clock.NewFake(localDate(2026, time.December, 23, 10, 0))
	s, err := Open(path, clk)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	events := []Event{
		{At: localDate(2026, time.December, 23, 9, 0), Kind: KindTaken, BreakKind: "short", DurationSeconds: 20},
		{At: localDate(2026, time.December, 23, 9, 10), Kind: KindTaken, BreakKind: "long", DurationSeconds: 300},
		{At: localDate(2026, time.December, 23, 9, 20), Kind: KindSkipped, BreakKind: "short"},
		{At: localDate(2026, time.December, 23, 9, 30), Kind: KindPostponed, BreakKind: "short"},
		{At: localDate(2026, time.December, 23, 9, 40), Kind: KindNatural, BreakKind: "short"},
	}
	for _, ev := range events {
		if err := s.Record(ev); err != nil {
			t.Fatalf("Record(%v): %v", ev, err)
		}
	}

	want := Day{Date: "2026-12-23", Taken: 2, Skipped: 1, Postponed: 1, Natural: 1, BreakSeconds: 320}
	hist := s.History(1)
	if len(hist) != 1 {
		t.Fatalf("History(1) len=%d, want 1", len(hist))
	}
	if hist[0] != want {
		t.Errorf("History(1)[0]=%+v, want %+v", hist[0], want)
	}

	// Raw file is one valid JSON event per line.
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read stats file: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) != len(events) {
		t.Fatalf("file has %d lines, want %d", len(lines), len(events))
	}
	for i, line := range lines {
		var ev Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Errorf("line %d is not valid JSON: %v (%q)", i, err, line)
		}
	}

	// Reload from disk produces the same aggregate.
	reloaded, err := Open(path, clk)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if got := reloaded.History(1)[0]; got != want {
		t.Errorf("reloaded History(1)[0]=%+v, want %+v", got, want)
	}
}

func TestDailyRolloverAtLocalMidnight(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.ndjson")
	clk := clock.NewFake(localDate(2026, time.December, 23, 23, 55))
	s, err := Open(path, clk)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Zero At means "use the store clock".
	if err := s.Record(Event{Kind: KindTaken, DurationSeconds: 20}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	clk.Advance(10 * time.Minute) // 2026-12-24 00:05 local
	if err := s.Record(Event{Kind: KindSkipped}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	hist := s.History(2)
	if len(hist) != 2 {
		t.Fatalf("History(2) len=%d, want 2", len(hist))
	}
	if hist[0].Date != "2026-12-23" || hist[0].Taken != 1 || hist[0].BreakSeconds != 20 {
		t.Errorf("day 1=%+v, want 2026-12-23 taken=1", hist[0])
	}
	if hist[1].Date != "2026-12-24" || hist[1].Skipped != 1 || hist[1].Taken != 0 {
		t.Errorf("day 2=%+v, want 2026-12-24 skipped=1", hist[1])
	}
}

func TestHistoryZeroFillsAndClampsWindow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.ndjson")
	clk := clock.NewFake(localDate(2026, time.December, 23, 12, 0))
	s, err := Open(path, clk)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Record(Event{At: clk.Now(), Kind: KindTaken}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	hist := s.History(7)
	if len(hist) != 7 {
		t.Fatalf("History(7) len=%d, want 7", len(hist))
	}
	if hist[0].Date != "2026-12-17" {
		t.Errorf("oldest date=%s, want 2026-12-17", hist[0].Date)
	}
	if hist[6].Date != "2026-12-23" || hist[6].Taken != 1 {
		t.Errorf("today=%+v, want 2026-12-23 taken=1", hist[6])
	}
	for i := 0; i < 6; i++ {
		if hist[i].Taken != 0 || hist[i].Skipped != 0 || hist[i].Postponed != 0 || hist[i].Natural != 0 {
			t.Errorf("day %d should be zero: %+v", i, hist[i])
		}
	}

	if got := s.History(0); len(got) != 1 || got[0].Date != "2026-12-23" {
		t.Errorf("History(0)=%+v, want single today", got)
	}
	if got := s.History(500); len(got) != 366 {
		t.Errorf("History(500) len=%d, want 366", len(got))
	}
}

func TestPartialTrailingLineIsIgnoredAndRepaired(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "stats.ndjson")
	clk := clock.NewFake(localDate(2026, time.December, 23, 12, 0))

	valid, err := json.Marshal(Event{
		At:        localDate(2026, time.December, 23, 10, 0),
		Kind:      KindTaken,
		BreakKind: "short",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	// A complete line followed by a truncated trailing line with no newline,
	// simulating a crash mid-append.
	content := string(valid) + "\n" + `{"at":"2026-12-23T11:00:00+01:00","kind":"tak`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	s, err := Open(path, clk)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	hist := s.History(1)
	if hist[0].Taken != 1 {
		t.Fatalf("Taken=%d, want 1 (truncated line ignored)", hist[0].Taken)
	}

	// The next append must start on a fresh line so it stays parseable.
	if err := s.Record(Event{At: localDate(2026, time.December, 23, 11, 30), Kind: KindSkipped}); err != nil {
		t.Fatalf("Record after truncated file: %v", err)
	}
	reloaded, err := Open(path, clk)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got := reloaded.History(1)[0]
	if got.Taken != 1 || got.Skipped != 1 {
		t.Errorf("reloaded=%+v, want taken=1 skipped=1", got)
	}
}

func TestRecordRejectsInvalidKindAndClosedStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stats.ndjson")
	s, err := Open(path, clock.NewFake(localDate(2026, time.December, 23, 12, 0)))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Record(Event{Kind: "bogus"}); err == nil {
		t.Fatal("Record(bogus) succeeded, want error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("invalid event should not create stats file (stat err=%v)", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := s.Record(Event{Kind: KindTaken}); err == nil {
		t.Fatal("Record on closed store succeeded, want error")
	}
}

func TestDefaultPathSharesConfigDirectory(t *testing.T) {
	p, err := DefaultPath()
	if err != nil {
		t.Fatalf("DefaultPath: %v", err)
	}
	if filepath.Base(p) != "stats.ndjson" {
		t.Errorf("base=%q, want stats.ndjson", filepath.Base(p))
	}
	if dir := filepath.Base(filepath.Dir(p)); dir != "Ruhzeit" {
		t.Errorf("dir=%q, want Ruhzeit", dir)
	}
}
