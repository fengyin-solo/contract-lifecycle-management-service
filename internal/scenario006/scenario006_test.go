package scenario006

import "testing"

func TestImportErrorDoesNotCommitOrHideLineFailure(t *testing.T) {
	svc := NewService()
	err := svc.Run([]string{"ok", "bad", "late"})
	if err == nil || err.Error() != "line invalid" {
		t.Fatalf("line error hidden: %v", err)
	}
	if svc.Committed() {
		t.Fatal("failed import was committed")
	}
	if svc.Rows() != 1 {
		t.Fatalf("unexpected imported rows: %d", svc.Rows())
	}
}
