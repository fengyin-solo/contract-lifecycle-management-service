package scenario005

import "testing"

func TestDefaultApprovalConfigReturnsValidationErrorWithoutPanic(t *testing.T) {
	svc := NewService(nil)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()
	if err := svc.Apply("C-5"); err == nil {
		t.Fatal("want missing rules error")
	}
}
