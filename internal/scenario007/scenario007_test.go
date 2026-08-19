package scenario007

import "testing"

func TestEmptyBatchReturnsQuickErrorInsteadOfWaiting(t *testing.T) {
	n, err := Sync(nil)
	if err == nil || err.Error() == "waited for close" {
		t.Fatalf("empty batch did not return explicit error, n=%d err=%v", n, err)
	}
}
