package scenario010

import "testing"

func TestFailedCommitDoesNotPublishSuccessEvent(t *testing.T) {
	svc := NewService(true)
	if err := svc.Confirm(); err == nil {
		t.Fatal("want commit error")
	}
	if svc.EventCount() != 0 {
		t.Fatalf("published success before commit: %d", svc.EventCount())
	}
	if svc.AuditCount() != 0 {
		t.Fatalf("recorded audit before commit: %d", svc.AuditCount())
	}
}
