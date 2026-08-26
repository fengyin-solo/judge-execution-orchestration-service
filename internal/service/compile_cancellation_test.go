package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"onlinejudge/internal/execution"
)

func TestCompileCancellationStopsRetry(t *testing.T) {
	svc := NewExecutionService(1)
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	finished := make(chan error, 1)
	var calls atomic.Int32

	go func() {
		finished <- svc.CompileSubmission(ctx, execution.Task{ID: "submission-cancel"}, func(callCtx context.Context) error {
			if calls.Add(1) == 1 {
				close(started)
			}
			<-callCtx.Done()
			return &execution.TemporaryError{Kind: "compiler_busy", Err: callCtx.Err()}
		})
	}()

	<-started
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("取消编译后返回了错误结果: %v", err)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("取消编译后又发起了后端请求: %d", got)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("取消编译后仍在继续等待后端")
	}
}
