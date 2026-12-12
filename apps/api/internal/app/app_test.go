package app

import (
	"os"
	"testing"

	"flow/api/internal/auth"
)

func TestPasswordRoundTrip(t *testing.T) {
	h, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if auth.VerifyPassword(h, "correct horse battery staple") != nil {
		t.Fatal("valid password rejected")
	}
	if auth.VerifyPassword(h, "wrong") == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestSlugify(t *testing.T) {
	if got := auth.Slugify("Acme Corp, Inc."); got != "acme-corp-inc" {
		t.Fatalf("got %q", got)
	}
	if got := auth.Slugify("!!!"); got != "company" {
		t.Fatalf("got %q", got)
	}
}

func TestIntegrationGuard(t *testing.T) {
	if os.Getenv("FLOW_TEST_DATABASE_URL") == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run DB integration tests")
	}
}
