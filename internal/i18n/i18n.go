// Package i18n holds the small backend message catalog used for native UI
// (status bar, notifications, overlay panels, and built-in break tips).
package i18n

import (
	"strings"

	"ruhzeit/internal/config"
)

// Supports language codes returned by the OS locale.
func IsSupportedLanguage(lang string) bool {
	for _, s := range config.SupportedLanguages {
		if lang == s {
			return true
		}
	}
	return false
}

// Supported returns whether lang has a backend catalog.
func Supported(lang string) bool {
	return IsSupportedLanguage(lang)
}

// Resolve turns a stored preference ("system", "en", "de") and the detected
// system language into an English or German UI language.
func Resolve(pref, system string) string {
	if pref != "" && pref != config.LanguageSystem && Supported(pref) {
		return pref
	}
	if Supported(system) {
		return system
	}
	return config.LanguageEnglish
}

// T looks up key in lang's catalog, falling back to English and then key.
func T(lang, key string) string {
	if m, ok := messages[lang]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	if v, ok := messages[config.LanguageEnglish][key]; ok {
		return v
	}
	return key
}

// Tf looks up key and replaces {name} placeholders with vals.
func Tf(lang, key string, vals map[string]string) string {
	out := T(lang, key)
	for k, v := range vals {
		out = strings.ReplaceAll(out, "{"+k+"}", v)
	}
	return out
}

func init() {
	for lang, cat := range generatedMessages {
		if _, ok := messages[lang]; !ok {
			messages[lang] = cat
		}
	}
}

var messages = map[string]map[string]string{
	config.LanguageEnglish: {
		// Menus
		"menu.file":            "File",
		"menu.breaks":          "Breaks",
		"menu.preferences":     "Preferences…",
		"menu.quit":            "Quit Ruhzeit",
		"menu.takeBreak":       "Take a Break Now",
		"menu.skipBreak":       "Skip Break",
		"menu.postponeBreak":   "Postpone Break",
		"menu.pause":           "Pause Breaks",
		"menu.resume":          "Resume Breaks",
		"menu.reset":           "Reset Schedule",
		"menu.show":            "Show Ruhzeit",
		"about.message":        "A mindful break reminder for macOS.",
		"status.loading":       "Loading…",
		"status.pausedManual":  "Breaks paused — manual",
		"status.awayPaused":    "Away — timer paused",
		"status.pausedDetail":  "Paused — {detail}",
		"status.breakProgress": "Break in progress",
		"status.breakIn":       "{kind} break in {time}",
		"kind.short":           "Short",
		"kind.long":            "Long",
		"kind.shortBreak":      "Short Break",
		"kind.longBreak":       "Long Break",
		"kind.shortLower":      "short",
		"kind.longLower":       "long",

		// Busy details
		"busy.inMeeting": "in a meeting",
		"busy.media":     "media playing",
		"busy.micMedia":  "in call · media",
		"busy.away":      "away",
		"busy.busy":      "busy",

		// Notifications
		"notify.title": "Your {kind} break starts soon",
		"notify.body":  "In {seconds} seconds. Tap to start now.",

		// Overlay
		"overlay.remaining": "REMAINING",
		"overlay.breathe":   "Breathe",
		"overlay.skip":      "Skip",
		"overlay.postpone":  "Postpone",
		"tip.fallback":      "Take a moment to relax.",

		// Built-in tips
		"tip.1":  "Look at something 20 feet away for 20 seconds.",
		"tip.2":  "Blink slowly 10 times to refresh your eyes.",
		"tip.3":  "Close your eyes and roll them in slow circles.",
		"tip.4":  "Cup your palms over closed eyes and relax.",
		"tip.5":  "Focus on a near object, then a distant one. Repeat 5 times.",
		"tip.10": "Stretch your arms above your head and hold for 10 seconds.",
		"tip.11": "Roll your shoulders backward 5 times, then forward 5 times.",
		"tip.12": "Tilt your head to each side, holding for 10 seconds each.",
		"tip.13": "Interlace your fingers and stretch your arms forward.",
		"tip.14": "Stand and gently twist your torso to each side.",
		"tip.15": "Extend each wrist and gently pull fingers back.",
		"tip.20": "Stand up and walk around for a minute.",
		"tip.21": "Do 10 jumping jacks to get your blood flowing.",
		"tip.22": "March in place for 30 seconds.",
		"tip.23": "Take a short walk to refill your water.",
		"tip.24": "Do 5 slow bodyweight squats.",
		"tip.30": "Inhale for 4 seconds, exhale for 6. Repeat 5 times.",
		"tip.31": "Box breathing: inhale 4, hold 4, exhale 4, hold 4.",
		"tip.32": "Close your eyes and follow your breath for 30 seconds.",
		"tip.40": "Sit tall: ears over shoulders, shoulders over hips.",
		"tip.41": "Drop your shoulders away from your ears.",
		"tip.42": "Adjust your screen so the top is at eye level.",
	},

	config.LanguageGerman: {
		// Menus
		"menu.file":            "Ablage",
		"menu.breaks":          "Pausen",
		"menu.preferences":     "Einstellungen…",
		"menu.quit":            "Ruhzeit beenden",
		"menu.takeBreak":       "Jetzt Pause machen",
		"menu.skipBreak":       "Pause überspringen",
		"menu.postponeBreak":   "Pause verschieben",
		"menu.pause":           "Pausen pausieren",
		"menu.resume":          "Pausen fortsetzen",
		"menu.reset":           "Zeitplan zurücksetzen",
		"menu.show":            "Ruhzeit anzeigen",
		"about.message":        "Ein achtsamer Pausenreminder für macOS.",
		"status.loading":       "Wird geladen…",
		"status.pausedManual":  "Pausen pausiert — manuell",
		"status.awayPaused":    "Abwesend — Timer pausiert",
		"status.pausedDetail":  "Pausiert — {detail}",
		"status.breakProgress": "Pause läuft",
		"status.breakIn":       "{kind} Pause in {time}",
		"kind.short":           "Kurze",
		"kind.long":            "Lange",
		"kind.shortBreak":      "Kurze Pause",
		"kind.longBreak":       "Lange Pause",
		"kind.shortLower":      "kurze",
		"kind.longLower":       "lange",

		// Busy details
		"busy.inMeeting": "in einem Meeting",
		"busy.media":     "Medien werden abgespielt",
		"busy.micMedia":  "im Anruf · Medien",
		"busy.away":      "abwesend",
		"busy.busy":      "beschäftigt",

		// Notifications
		"notify.title": "Deine {kind} Pause beginnt gleich",
		"notify.body":  "In {seconds} Sekunden. Tippen zum sofortigen Starten.",

		// Overlay
		"overlay.remaining": "VERBLEIBEND",
		"overlay.breathe":   "Atmen",
		"overlay.skip":      "Überspringen",
		"overlay.postpone":  "Verschieben",
		"tip.fallback":      "Nimm dir einen Moment zum Entspannen.",

		// Built-in tips
		"tip.1":  "Blicke 20 Sekunden lang auf einen Punkt etwa 6 Meter entfernt.",
		"tip.2":  "Blinzele 10-mal langsam, um deine Augen zu erfrischen.",
		"tip.3":  "Schließe die Augen und kreise sie langsam.",
		"tip.4":  "Lege deine Handflächen auf die geschlossenen Augen und entspanne.",
		"tip.5":  "Fokussiere einen nahen Gegenstand, dann einen fernen. 5-mal wiederholen.",
		"tip.10": "Strecke die Arme über den Kopf und halte 10 Sekunden.",
		"tip.11": "Rolle die Schultern 5-mal zurück, dann 5-mal nach vorn.",
		"tip.12": "Neige den Kopf abwechselnd zur Seite und halte jeweils 10 Sekunden.",
		"tip.13": "Verschränke die Finger und strecke die Arme nach vorn.",
		"tip.14": "Steh auf und drehe den Oberkörper sanft zur Seite.",
		"tip.15": "Strecke die Handgelenke und ziehe die Finger sanft nach hinten.",
		"tip.20": "Steh auf und geh eine Minute umher.",
		"tip.21": "Mach 10 Hampelmänner, um den Kreislauf anzuregen.",
		"tip.22": "Marschiere 30 Sekunden auf der Stelle.",
		"tip.23": "Geh eine kurze Runde und füll dein Wasser auf.",
		"tip.24": "Mach 5 langsame Kniebeugen mit dem eigenen Körpergewicht.",
		"tip.30": "4 Sekunden einatmen, 6 Sekunden ausatmen. 5-mal wiederholen.",
		"tip.31": "Boxatmung: 4 einatmen, 4 halten, 4 ausatmen, 4 halten.",
		"tip.32": "Schließe die Augen und folge 30 Sekunden lang deinem Atem.",
		"tip.40": "Sitz aufrecht: Ohren über Schultern, Schultern über Hüften.",
		"tip.41": "Lass die Schultern von den Ohren weg sinken.",
		"tip.42": "Stell den Bildschirm so ein, dass die Oberkante auf Augenhöhe ist.",
	},
}
