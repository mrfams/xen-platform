package pack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPackEvidence verifies every country pack line, account and pay element
// from the pack JSON itself. Each line's own test cases are evaluated by the
// independent rule calculator. The result is written as a machine-readable
// report that the capability gate consumes. Expected values come from the
// pack data, never from the product engine.
func TestPackEvidence(t *testing.T) {
	type lineEv struct {
		Pack  string `json:"pack"`
		Code  string `json:"code"`
		Tests int    `json:"tests"`
	}
	type packEv struct {
		Key      string   `json:"key"`
		Country  string   `json:"country"`
		Currency string   `json:"currency"`
		Lines    []lineEv `json:"lines"`
		Accounts []string `json:"accounts"`
		Elements []string `json:"elements"`
	}
	paths := ListPacks()
	if len(paths) == 0 {
		t.Fatal("no country packs found")
	}
	var out []packEv
	for _, pth := range paths {
		p, err := LoadPack(pth)
		if err != nil {
			t.Fatalf("load %s: %v", pth, err)
		}
		if err := p.Test(); err != nil {
			t.Fatalf("pack %s rule tests failed: %v", p.Key, err)
		}
		pe := packEv{Key: p.Key, Country: p.Country, Currency: p.Currency}
		accts := map[string]bool{}
		for _, a := range p.Accounts {
			if a.Code == "" || a.Name == "" || a.Type == "" || a.Normal == "" {
				t.Fatalf("pack %s has incomplete account %+v", p.Key, a)
			}
			if accts[a.Code] {
				t.Fatalf("pack %s has duplicate account %s", p.Key, a.Code)
			}
			accts[a.Code] = true
			pe.Accounts = append(pe.Accounts, a.Code)
		}
		elems := map[string]bool{}
		for _, e := range p.PayElements {
			if e.Code == "" || e.Name == "" || e.Kind == "" {
				t.Fatalf("pack %s has incomplete pay element %+v", p.Key, e)
			}
			if elems[e.Code] {
				t.Fatalf("pack %s has duplicate pay element %s", p.Key, e.Code)
			}
			elems[e.Code] = true
			pe.Elements = append(pe.Elements, e.Code)
		}
		for _, l := range p.Lines {
			if len(l.Tests) == 0 {
				t.Fatalf("pack %s line %s has no rule test cases", p.Key, l.Code)
			}
			if l.AccountCode != "" && !accts[l.AccountCode] {
				t.Fatalf("pack %s line %s references missing account %s", p.Key, l.Code, l.AccountCode)
			}
			pe.Lines = append(pe.Lines, lineEv{Pack: p.Key, Code: l.Code, Tests: len(l.Tests)})
		}
		out = append(out, pe)
	}
	report := map[string]any{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
		"test":        "pack.TestPackEvidence",
		"packs":       out,
	}
	b, err := json.MarshalIndent(report, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join("..", "..", "..", "..", "artifacts", "pack-rule-evidence.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("create tools dir: %v", err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		t.Fatalf("write evidence report: %v", err)
	}
}
