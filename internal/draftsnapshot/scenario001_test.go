package scenario001

import "testing"

func TestDraftSnapshotDoesNotFollowLaterCallerMutation(t *testing.T) {
	svc := NewService()
	batch := []*Draft{{Code: "C-1", Party: "Alpha", Amount: 10, Status: "approved"}}
	svc.Submit(batch)
	batch[0].Party = "Beta"
	batch[0].Status = "draft"
	got := svc.Result()
	if got.Detail.Party != "Alpha" || got.Detail.Status != "approved" {
		t.Fatalf("detail followed caller mutation: %+v", got.Detail)
	}
	if len(got.Exported) != 1 || got.Exported[0].Party != "Alpha" {
		t.Fatalf("export used changed party: %+v", got.Exported)
	}
	if got.Approved != 1 {
		t.Fatalf("approved count changed after submit: %d", got.Approved)
	}
}
