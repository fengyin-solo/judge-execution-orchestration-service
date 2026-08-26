package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestBusinessRejectionIsNotRetried(t *testing.T) {
	svc := NewExecutionService(1)
	rejected := errors.New("submission rejected")
	var calls atomic.Int32
	err := svc.RejectNonTemporary(context.Background(), func(context.Context) error {
		calls.Add(1)
		return rejected
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("业务拒绝类型被改写: %v", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("业务拒绝被重复请求: %d", got)
	}
}
