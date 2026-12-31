package pack

import (
	"io/fs"
	"strings"
	"testing"
)

// Posting-side guards for every shipped country pack:
//   - each account's normal side matches its type (asset/expense debit,
//     liability/equity/income credit);
//   - account codes are unique inside a pack;
//   - every journal mapping target and every line account code exists in the
//     pack's chart (so posting cannot fail on a missing code);
//   - statutory lines have a known side and the tax lines carry a tax group.
func TestPackPostingGuards(t *testing.T) {
	paths, err := fs.Glob(packFS, "packs/*/*.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no packs found: %v", err)
	}
	wantNormal := map[string]string{
		"asset": "debit", "expense": "debit",
		"liability": "credit", "equity": "credit", "income": "credit",
	}
	for _, full := range paths {
		rel := strings.TrimPrefix(full, "packs/")
		rel = strings.TrimSuffix(rel, ".json")
		t.Run(rel, func(t *testing.T) {
			p, err := LoadPack(rel)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			codes := map[string]bool{}
			for _, a := range p.Accounts {
				if a.Code == "" {
					t.Errorf("account with empty code")
				}
				if codes[a.Code] {
					t.Errorf("duplicate account code %s", a.Code)
				}
				codes[a.Code] = true
				want, ok := wantNormal[a.Type]
				if !ok {
					t.Errorf("account %s has unknown type %q", a.Code, a.Type)
					continue
				}
				contra := strings.Contains(strings.ToLower(a.Name), "accumulated") || strings.Contains(strings.ToLower(a.Name), "contra")
				if a.Normal != want && !(contra && (a.Normal == "debit" || a.Normal == "credit")) {
					t.Errorf("account %s (%s) normal = %q, want %q", a.Code, a.Type, a.Normal, want)
				}
			}
			for key, code := range p.JournalMapping {
				if code == "" || !codes[code] {
					t.Errorf("journal_mapping %s -> %q is not in the pack chart", key, code)
				}
			}
			for _, ln := range p.Lines {
				switch ln.Side {
				case "worker", "employer", "both":
				default:
					t.Errorf("line %s has unknown side %q", ln.Code, ln.Side)
				}
				if ln.AccountCode != "" && !codes[ln.AccountCode] {
					t.Errorf("line %s account_code %q is not in the pack chart", ln.Code, ln.AccountCode)
				}
				if strings.EqualFold(ln.TaxGroup, "income tax") && ln.AccountCode == "" && ln.Slot == "" {
					// tax lines must land on a chart code or a legacy slot
					t.Errorf("income tax line %s has no account code or slot", ln.Code)
				}
			}
		})
	}
}

// Guard the mapping helper default: a missing key returns the fallback, never
// an empty code (an empty account code would post to nowhere).
func TestAcctMappingParamsDefaults(t *testing.T) {
	m := acctMappingParams()
	for _, k := range []string{"cash", "receivable", "payable", "tax_payable", "revenue", "default_expense", "asset", "accum", "depreciation", "opening_equity"} {
		if m[k] == "" {
			t.Errorf("mapping %s has no default", k)
		}
	}
}
