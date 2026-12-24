package i18n

import "testing"

func TestResolve(t *testing.T) {
	cases := []struct{ pref, system, want string }{
		{"de", "en", "de"},
		{"en", "de", "en"},
		{"system", "de", "de"},
		{"system", "en", "en"},
		{"system", "fr", "en"},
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
	de := messages["de"]
	if len(en) != len(de) {
		t.Fatalf("en keys=%d de keys=%d", len(en), len(de))
	}
	for k := range en {
		if _, ok := de[k]; !ok {
			t.Errorf("missing German key %q", k)
		}
	}
}
