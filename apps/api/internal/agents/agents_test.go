package agents

import "testing"

// Pack choice follows the country answer. Countries without a pack take
// the self-serve path (empty pack) instead of a forced US pack.
func TestOnboardDraftPackByCountry(t *testing.T) {
	cases := []struct {
		country   string
		wantPack  string
		wantServe bool
	}{
		{"US", "us-2024", false},
		{"us", "us-2024", false},
		{"UK", "uk-2024", false},
		{"GB", "uk-2024", false},
		{"GM", "gm-2026", false},
		{"Gambia", "gm-2026", false},
		{"ZZ", "", true},
		{"", "us-2024", false}, // legacy default for old callers
	}
	for _, c := range cases {
		d := OnboardDraft(map[string]any{"country": c.country})
		if d["pack"] != c.wantPack {
			t.Errorf("country %q: pack got %v, want %q", c.country, d["pack"], c.wantPack)
		}
		if d["self_serve"] != c.wantServe {
			t.Errorf("country %q: self_serve got %v, want %v", c.country, d["self_serve"], c.wantServe)
		}
	}
}
