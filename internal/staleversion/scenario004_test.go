package scenario004

import "testing"

func TestStaleCallbackCannotOverwriteCompletedContract(t *testing.T) {
	svc := NewService()
	svc.Start("C-42")
	svc.RetrySuccess("C-42")
	svc.FireStale()
	if svc.Detail().Status != "succeeded" {
		t.Fatalf("detail regressed: %+v", svc.Detail())
	}
	if svc.List().Status != "succeeded" {
		t.Fatalf("list regressed: %+v", svc.List())
	}
	if svc.EffectCount("C-42") != 1 {
		t.Fatalf("side effect count=%d", svc.EffectCount("C-42"))
	}
}
