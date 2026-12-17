package pack

import (
	"testing"
)

// Every embedded pack must pass its own line tests before install.
func TestEmbeddedPacksPassOwnTests(t *testing.T) {
	for _, path := range []string{"gm/2026", "us/2024", "gb/2024", "ke/2026"} {
		p, err := LoadPack(path)
		if err != nil {
			t.Fatalf("%s load: %v", path, err)
		}
		if err := p.Test(); err != nil {
			t.Errorf("%s tests: %v", path, err)
		}
	}
}

// A pack with a deliberately wrong tax number must fail Test(),
// so InstallPack (which tests first) writes nothing.
func TestWrongPackFailsTests(t *testing.T) {
	p, err := LoadPack("gm/2026")
	if err != nil {
		t.Fatal(err)
	}
	p.Lines[0].Tests[2].Expected = 999999 // wrong PAYE for 500000 gross
	if err := p.Test(); err == nil {
		t.Error("wrong expected value must fail pack tests")
	}
}
