package scenario003

import "testing"

func TestRejectedPaymentIsNotRetriedOrCommitted(t *testing.T) {
	svc := NewService(NewAdapter(RejectError{"limit refused"}))
	err := svc.Submit()
	if err == nil {
		t.Fatal("want reject error")
	}
	if svc.Calls() != 1 {
		t.Fatalf("business reject was retried: %d calls", svc.Calls())
	}
	if svc.Rows() != 0 {
		t.Fatalf("reject left committed rows: %d", svc.Rows())
	}
	if PublicStatus(err) != "rejected" {
		t.Fatalf("wrong public status: %s", PublicStatus(err))
	}
}
