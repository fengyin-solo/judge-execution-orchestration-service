package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCanceledWorkerAcquireReturns(t *testing.T) {
	svc := NewExecutionService(1)
	firstRelease, err := svc.AcquireWorker(context.Background())
	if err != nil {
		t.Fatalf("占用首个槽位失败: %v", err)
	}
	defer firstRelease()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := svc.AcquireWorker(ctx); done <- err }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("取消槽位等待返回错误: %v", err)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("提交取消后仍在等待 worker 槽位")
	}
}
