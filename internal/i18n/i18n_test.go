package i18n

import (
	"testing"

	"ruhzeit/internal/config"
)

func TestResolve(t *testing.T) {
	cases := []struct{ pref, system, want string }{
		{"de", "en", "de"},
		{"en", "de", "en"},
		{"system", "de", "de"},
		{"system", "en", "en"},
		{"system", "fr", "fr"},
		{"system", "xx", "en"},
		{"", "de", "de"},
		{"bogus", "de", "de"},
	}
	for _, c := range cases {
		if got := Resolve(c.pref, c.system); got != c.want {
			t.Errorf("Resolve(%q,%q)=%q, want %q", c.pref, c.system, got, c.want)
		}
	}
}

func TestTmFallbackAndPlaceholders(t *testing.T) {
	if got := T("de", "menu.preferences"); got != "Einstellungen…" {
		t.Errorf("de prefs=%q", got)
	}
	// Missing in German falls back to English.
	if got := T("de", "does.not.exist"); got != "does.not.exist" {
		t.Errorf("missing key=%q", got)
	}
	if got := Tf("en", "notify.body", map[string]string{"seconds": "10"}); got != "In 10 seconds. Tap to start now." {
		t.Errorf("notify.body=%q", got)
	}
	if got := Tf("de", "status.breakIn", map[string]string{"kind": "Kurze", "time": "05:00"}); got != "Kurze Pause in 05:00" {
		t.Errorf("status.breakIn=%q", got)
	}
}

func TestCatalogKeyParity(t *testing.T) {
	en := messages["en"]
	if len(config.SupportedLanguages) < 40 {
		t.Fatalf("expected at least 40 supported languages, got %d", len(config.SupportedLanguages))
	}
	for _, lang := range config.SupportedLanguages {
		cat, ok := messages[lang]
		if !ok {
			t.Errorf("missing catalog for %q", lang)
			continue
		}
		if len(cat) != len(en) {
			t.Errorf("%s keys=%d, want %d", lang, len(cat), len(en))
		}
		for k := range en {
			if _, ok := cat[k]; !ok {
				t.Errorf("%s missing key %q", lang, k)
			}
		}
	}
}
