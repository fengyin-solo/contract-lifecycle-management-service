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

// TestCancelOnlyAffectsCurrentRequest 确保取消只会阻断当次请求：
// 被取消的请求失败，紧接着的正常请求必须成功并产生下游调用，
// 并且被取消请求的 ctx 不会残留到后续任何请求中。
func TestCancelOnlyAffectsCurrentRequest(t *testing.T) {
	svc := NewService()

	// 第一次：已取消的请求，应当失败。
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.Process(canceled, Request{Code: "old", Steps: 1}); err == nil {
		t.Fatal("canceled request should fail")
	}

	// 第二次：正常请求，必须成功且产生一次下游调用。
	got, err := svc.Process(context.Background(), Request{Code: "new", Steps: 1})
	if err != nil {
		t.Fatalf("next request inherited old cancel: %v", err)
	}
	if got.Calls != 1 {
		t.Fatalf("want one downstream call after clean request, got %d", got.Calls)
	}

	// 第三次：再次取消的请求，也应失败，且不影响后续。
	canceled2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	if _, err := svc.Process(canceled2, Request{Code: "old2", Steps: 1}); err == nil {
		t.Fatal("second canceled request should fail")
	}

	// 第四次：正常请求，仍必须成功。
	if _, err := svc.Process(context.Background(), Request{Code: "new2", Steps: 1}); err != nil {
		t.Fatalf("request after second cancel should succeed, got: %v", err)
	}
}
