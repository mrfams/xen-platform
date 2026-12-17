package accounting

import "testing"

func TestSplitDeferredExact(t *testing.T) {
	got, err := splitDeferred(10000, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{3333, 3333, 3334}
	if len(got) != 3 {
		t.Fatalf("len %d", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("month %d = %d want %d", i, got[i], want[i])
		}
	}
	got, _ = splitDeferred(12000, 12)
	var sum int64
	for _, v := range got {
		sum += v
	}
	if sum != 12000 {
		t.Fatalf("sum %d", sum)
	}
	if _, err := splitDeferred(100, 0); err == nil {
		t.Fatal("0 months must fail")
	}
	if _, err := splitDeferred(0, 3); err == nil {
		t.Fatal("0 total must fail")
	}
	if _, _, err := monthOf("2026-13-01"); err == nil {
		t.Fatal("bad month must fail")
	}
}

func TestWebhookURLGuard(t *testing.T) {
	bad := []string{
		"http://localhost/x", "http://127.0.0.1/x", "http://10.0.0.5/x",
		"http://192.168.1.1/x", "http://172.16.0.1/x", "http://[::1]/x",
		"ftp://example.com/x", "example.com/x", "",
	}
	for _, u := range bad {
		if webhookURLAllowed(u) {
			t.Fatalf("must refuse %q", u)
		}
	}
	good := "https://hooks.example.com/payroll"
	if !webhookURLAllowed(good) {
		t.Fatalf("must allow %q", good)
	}
	if webhookSign("", []byte("x")) != "" {
		t.Fatal("no secret = no signature")
	}
	if webhookSign("s3cr3t", []byte("x")) == "" {
		t.Fatal("secret must sign")
	}
}
