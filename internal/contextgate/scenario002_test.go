package scenario002

import (
	"context"
	"testing"
)

func TestCanceledContractCheckDoesNotPoisonNextRequest(t *testing.T) {
	svc := NewService()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.Process(canceled, Request{Code: "old", Steps: 1}); err == nil {
		t.Fatal("first canceled request should fail")
	}
	got, err := svc.Process(context.Background(), Request{Code: "new", Steps: 1})
	if err != nil {
		t.Fatalf("next request inherited old cancel: %v", err)
	}
	if got.Calls != 1 {
		t.Fatalf("want one downstream call after clean request, got %d", got.Calls)
	}
}
