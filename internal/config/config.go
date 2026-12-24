// Package config holds the typed application configuration and an atomic
// on-disk store. Configuration is grouped by concern; runtime state (e.g.
// "is the user currently paused") is intentionally NOT persisted here.
package config

import (
	"strings"
	"time"
)

// CurrentSchemaVersion is the on-disk configuration schema version written by
// this build. Bump it whenever a change needs to migrate an older file, and
// add the corresponding step to Config.migrate.
const CurrentSchemaVersion = 1

// Config is the user-facing settings for Ruhzeit. All durations are stored as
// time.Duration in memory; on-disk JSON uses string forms (e.g. "10m", "20s")
// via custom marshalling so the file is human-editable.
type Config struct {
	// Version is the schema version of the file this Config was loaded from
	// (or written with). Zero means a file predating schema versioning.
	Version      int                `json:"version"`
	Schedule     ScheduleConfig     `json:"schedule"`
	Notification NotificationConfig `json:"notification"`
	Display      DisplayConfig      `json:"display"`
	WorkingHours WorkingHoursConfig `json:"workingHours"`
	Idle         IdleConfig         `json:"idle"`
	General      GeneralConfig      `json:"general"`
}

// ScheduleConfig controls when breaks fire.
type ScheduleConfig struct {
	// ShortInterval is the time between short breaks.
	ShortInterval Duration `json:"shortInterval"`
	// ShortDuration is how long a short break lasts.
	ShortDuration Duration `json:"shortDuration"`
	// LongEvery is the number of short breaks before a long break replaces one.
	LongEvery int `json:"longEvery"`
	// LongDuration is how long a long break lasts.
	LongDuration Duration `json:"longDuration"`
	// PostponeShort is the delay applied when postponing a short break.
	PostponeShort Duration `json:"postponeShort"`
	// PostponeLong is the delay applied when postponing a long break.
	PostponeLong Duration `json:"postponeLong"`
}

// NotificationConfig controls the pre-break warning notification.
type NotificationConfig struct {
	Enabled     bool     `json:"enabled"`
	WarnShort   Duration `json:"warnShort"` // how long before a short break to warn
	WarnLong    Duration `json:"warnLong"`
	PlaySound   bool     `json:"playSound"`
	ShowActions bool     `json:"showActions"` // Skip / Postpone buttons in notification
}

// DisplayConfig controls how break screens look.
type DisplayConfig struct {
	Theme            string `json:"theme"` // "system", "light", "dark"
	Fullscreen       bool   `json:"fullscreen"`
	AllMonitors      bool   `json:"allMonitors"`
	ShowExerciseTips bool   `json:"showExerciseTips"`
	ShowBreathing    bool   `json:"showBreathing"` // breathing guide on long breaks
	AccentColor      string `json:"accentColor"`   // hex like "#0ea5e9"
}

// WorkingHoursConfig limits when breaks fire to certain hours/days.
type WorkingHoursConfig struct {
	Enabled bool `json:"enabled"`
	// Days is a 7-element bool slice, index 0 = Sunday.
	Days [7]bool `json:"days"`
	// StartMinute / EndMinute are minutes-since-midnight in local time.
	StartMinute int `json:"startMinute"`
	EndMinute   int `json:"endMinute"`
}

// IdleConfig controls idle-aware behavior.
type IdleConfig struct {
	// PauseWhenIdle pauses the schedule when the system is idle for IdleThreshold.
	PauseWhenIdle bool     `json:"pauseWhenIdle"`
	IdleThreshold Duration `json:"idleThreshold"`
	// NaturalBreaks: if the user is idle for at least the upcoming break's
	// duration before it fires, count it as a "natural break" and reset.
	NaturalBreaks bool `json:"naturalBreaks"`
	// PauseWhenBusy pauses the schedule when the user is detected to be in
	// a meeting (microphone in use) or watching/listening to media. Resumes
	// automatically when those signals clear. Catches Zoom/Meet/Teams
	// calls, YouTube/Netflix playback, etc.
	PauseWhenBusy bool `json:"pauseWhenBusy"`
	// MediaCountsAsActivity means active media playback (meetings, videos,
	// music) prevents the idle "Away" pause: lack of keyboard/mouse input
	// while something is playing is treated as watching, not being away.
	// Whether media pauses the countdown as *busy* is still controlled by
	// PauseWhenBusy — with PauseWhenBusy off and this on, breaks keep
	// counting down during movies.
	MediaCountsAsActivity bool `json:"mediaCountsAsActivity"`
}

// Language values accepted by GeneralConfig.Language. "system" follows the
// host OS preferred language; the others are explicit overrides.
const (
	LanguageSystem  = "system"
	LanguageEnglish = "en"
	LanguageGerman  = "de"
)

// SupportedLanguages lists language codes that have translations. "system"
// is the auto-detect option and is handled separately.
var SupportedLanguages = []string{
	"en", "de", "es", "fr", "it", "pt", "nl", "pl", "ru", "uk",
	"tr", "ja", "ko", "zh-CN", "zh-TW", "ar", "hi", "bn", "id", "ms",
	"vi", "th", "fa", "ur", "mr", "te", "ta", "sw", "fil", "ro",
	"el", "cs", "sv", "hu", "da", "fi", "no", "he", "bg", "hr",
}

// IsSupportedLanguage reports whether lang is an explicit translated locale.
func IsSupportedLanguage(lang string) bool {
	for _, s := range SupportedLanguages {
		if lang == s {
			return true
		}
	}
	return false
}

// NormalizeLanguage maps any stored/requested language to a supported value.
// Unknown or empty values fall back to "system".
func NormalizeLanguage(lang string) string {
	if lang == LanguageSystem || IsSupportedLanguage(lang) {
		return lang
	}
	return LanguageSystem
}

// NormalizeSystemLanguage maps an OS locale tag (e.g. "de-DE", "zh-Hans-CN",
// "pt_BR", "en_US") onto one of the supported language codes.
func NormalizeSystemLanguage(raw string) string {
	r := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "_", "-"))
	if r == "" {
		return LanguageEnglish
	}
	if strings.HasPrefix(r, "zh") {
		if strings.Contains(r, "hant") || strings.Contains(r, "tw") || strings.Contains(r, "hk") || strings.Contains(r, "mo") {
			return "zh-TW"
		}
		return "zh-CN"
	}
	if strings.HasPrefix(r, "fil") || r == "tl" || strings.HasPrefix(r, "tl-") {
		return "fil"
	}
	if strings.HasPrefix(r, "nb") || strings.HasPrefix(r, "nn") || r == "no" || strings.HasPrefix(r, "no-") {
		return "no"
	}
	if strings.HasPrefix(r, "iw") || strings.HasPrefix(r, "he") {
		return "he"
	}
	base := r
	if i := strings.IndexByte(r, '-'); i >= 0 {
		base = r[:i]
	}
	if IsSupportedLanguage(base) {
		return base
	}
	return LanguageEnglish
}

// GeneralConfig holds miscellaneous settings.
type GeneralConfig struct {
	StartAtLogin   bool   `json:"startAtLogin"`
	ShowInDock     bool   `json:"showInDock"`
	StatusBarTitle bool   `json:"statusBarTitle"` // show countdown text in menu bar
	Language       string `json:"language"`       // "system", "en", or "de"
}

// Default returns a sensible default configuration.
func Default() Config {
	allWeekdays := [7]bool{false, true, true, true, true, true, false}
	return Config{
		Version: CurrentSchemaVersion,
		Schedule: ScheduleConfig{
			ShortInterval: Duration(10 * time.Minute),
			ShortDuration: Duration(20 * time.Second),
			LongEvery:     3,
			LongDuration:  Duration(5 * time.Minute),
			PostponeShort: Duration(2 * time.Minute),
			PostponeLong:  Duration(5 * time.Minute),
		},
		Notification: NotificationConfig{
			Enabled:     true,
			WarnShort:   Duration(10 * time.Second),
			WarnLong:    Duration(30 * time.Second),
			PlaySound:   false,
			ShowActions: true,
		},
		Display: DisplayConfig{
			Theme:            "system",
			Fullscreen:       true,
			AllMonitors:      true,
			ShowExerciseTips: true,
			ShowBreathing:    true,
			AccentColor:      "#0ea5e9",
		},
		WorkingHours: WorkingHoursConfig{
			Enabled:     false,
			Days:        allWeekdays,
			StartMinute: 9 * 60,
			EndMinute:   17 * 60,
		},
		Idle: IdleConfig{
			PauseWhenIdle:         true,
			IdleThreshold:         Duration(2 * time.Minute),
			NaturalBreaks:         true,
			PauseWhenBusy:         true,
			MediaCountsAsActivity: true,
		},
		General: GeneralConfig{
			StartAtLogin:   false,
			ShowInDock:     false,
			StatusBarTitle: true,
			Language:       LanguageSystem,
		},
	}
}

// Validate clamps each field into a sane range and applies defaults for
// any obviously-bad values. Returns true if anything was changed.
func (c *Config) Validate() bool {
	d := Default()
	changed := false

	// Any config that passes through Validate is, by definition, current:
	// stamp the schema version so a partially-built config from the UI (which
	// may not carry the field) can never persist a stale version.
	if c.Version != CurrentSchemaVersion {
		c.Version = CurrentSchemaVersion
		changed = true
	}

	clampDur := func(v *Duration, min, max, def time.Duration) {
		td := time.Duration(*v)
		if td < min || td > max {
			*v = Duration(def)
			changed = true
		}
	}
	clampInt := func(v *int, min, max, def int) {
		if *v < min || *v > max {
			*v = def
			changed = true
		}
	}

	// Schedule
	clampDur(&c.Schedule.ShortInterval, time.Minute, 6*time.Hour, time.Duration(d.Schedule.ShortInterval))
	clampDur(&c.Schedule.ShortDuration, 5*time.Second, 10*time.Minute, time.Duration(d.Schedule.ShortDuration))
	clampInt(&c.Schedule.LongEvery, 1, 20, d.Schedule.LongEvery)
	clampDur(&c.Schedule.LongDuration, 30*time.Second, time.Hour, time.Duration(d.Schedule.LongDuration))
	clampDur(&c.Schedule.PostponeShort, time.Minute, time.Hour, time.Duration(d.Schedule.PostponeShort))
	clampDur(&c.Schedule.PostponeLong, time.Minute, 2*time.Hour, time.Duration(d.Schedule.PostponeLong))

	// Notification
	clampDur(&c.Notification.WarnShort, 0, 5*time.Minute, time.Duration(d.Notification.WarnShort))
	clampDur(&c.Notification.WarnLong, 0, 10*time.Minute, time.Duration(d.Notification.WarnLong))

	// Display
	switch c.Display.Theme {
	case "light", "dark", "system":
	default:
		c.Display.Theme = d.Display.Theme
		changed = true
	}
	if c.Display.AccentColor == "" {
		c.Display.AccentColor = d.Display.AccentColor
		changed = true
	}

	// Working hours
	clampInt(&c.WorkingHours.StartMinute, 0, 24*60-1, d.WorkingHours.StartMinute)
	clampInt(&c.WorkingHours.EndMinute, 0, 24*60, d.WorkingHours.EndMinute)
	if c.WorkingHours.EndMinute <= c.WorkingHours.StartMinute {
		// The window is empty or inverted. Repair it to a default-length
		// window anchored at the start, rolling the start back if that
		// would run past midnight. IsWorkingNow requires End > Start, so
		// leaving the window inverted would silently disable every break.
		window := d.WorkingHours.EndMinute - d.WorkingHours.StartMinute
		if end := c.WorkingHours.StartMinute + window; end <= 24*60 {
			c.WorkingHours.EndMinute = end
		} else {
			c.WorkingHours.StartMinute = 24*60 - window
			c.WorkingHours.EndMinute = 24 * 60
		}
		changed = true
	}

	// Idle
	clampDur(&c.Idle.IdleThreshold, 30*time.Second, time.Hour, time.Duration(d.Idle.IdleThreshold))

	// General
	if norm := NormalizeLanguage(c.General.Language); norm != c.General.Language {
		c.General.Language = norm
		changed = true
	}

	return changed
}

// IsWorkingNow returns true if the given time falls within configured working
// hours, or if working hours are disabled (always true).
func (c *Config) IsWorkingNow(t time.Time) bool {
	if !c.WorkingHours.Enabled {
		return true
	}
	if !c.WorkingHours.Days[int(t.Weekday())] {
		return false
	}
	mins := t.Hour()*60 + t.Minute()
	return mins >= c.WorkingHours.StartMinute && mins < c.WorkingHours.EndMinute
}

// NextWorkingStart returns the first future working-window start strictly
// after from. It assumes working hours are enabled; if no days are selected
// it falls back to from+1h so callers never receive a zero time.
func (c *Config) NextWorkingStart(from time.Time) time.Time {
	anyDay := false
	for _, d := range c.WorkingHours.Days {
		if d {
			anyDay = true
			break
		}
	}
	if !anyDay {
		return from.Add(time.Hour)
	}
	for i := 0; i < 8; i++ {
		// Wall-clock arithmetic via time.Date so DST transitions between
		// midnight and the window start don't shift the configured time.
		start := time.Date(from.Year(), from.Month(), from.Day()+i,
			c.WorkingHours.StartMinute/60, c.WorkingHours.StartMinute%60,
			0, 0, from.Location())
		if !c.WorkingHours.Days[int(start.Weekday())] {
			continue
		}
		if start.After(from) {
			return start
		}
	}
	return from.Add(24 * time.Hour)
}
