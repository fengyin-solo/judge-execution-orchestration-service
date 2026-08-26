package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestCanceledArtifactFetchStopsRetry(t *testing.T) {
	svc := NewExecutionService(1)
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	var calls atomic.Int32
	go func() {
		done <- svc.RetryArtifactFetch(ctx, func(callCtx context.Context) error {
			if calls.Add(1) == 1 {
				close(started)
			}
			<-callCtx.Done()
			return callCtx.Err()
		})
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("取消制品拉取返回错误: %v", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("取消后仍重试制品下载: %d", calls.Load())
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("取消后制品下载仍未停止")
	}
}
