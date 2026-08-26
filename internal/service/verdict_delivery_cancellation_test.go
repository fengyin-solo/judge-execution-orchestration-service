package service

import (
	"context"
	"errors"
	"onlinejudge/internal/execution"
	"testing"
	"time"
)

func TestCanceledVerdictDeliveryUnblocks(t *testing.T) {
	svc := NewExecutionService(1)
	ctx, cancel := context.WithCancel(context.Background())
	output := make(chan execution.Verdict)
	done := make(chan error, 1)
	go func() { done <- svc.DispatchVerdict(ctx, output, execution.Verdict{TaskID: "blocked-send"}) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("取消发送返回错误: %v", err)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("客户端取消后结果发送仍阻塞")
	}
}
