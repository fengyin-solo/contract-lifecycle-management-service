package scenario009

import "testing"

func TestPooledRequestDoesNotReusePreviousTenant(t *testing.T) {
	svc := &Service{}
	if got := svc.Handle("tenant-a", "C9"); got != "tenant-a" {
		t.Fatal(got)
	}
	if got := svc.Handle("", "C10"); got != "" {
		t.Fatalf("tenant leaked into next request: %q", got)
	}
	if svc.LastLog() != "" {
		t.Fatalf("async log used stale tenant: %q", svc.LastLog())
	}
}
