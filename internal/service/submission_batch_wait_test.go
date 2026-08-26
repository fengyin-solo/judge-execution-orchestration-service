package service

import (
	"context"
	"onlinejudge/internal/execution"
	"testing"
	"time"
)

func TestBatchWaitsForAllSubmissions(t *testing.T) {
	svc := NewExecutionService(1)
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	tasks := []execution.Task{{ID: "batch-a"}}
	go func() {
		done <- svc.ExecuteBatch(context.Background(), tasks, func(context.Context, execution.Task) error { close(started); <-release; return nil })
	}()
	<-started
	select {
	case err := <-done:
		t.Fatalf("批量判题在提交结束前返回: %v", err)
	case <-time.After(80 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("批量判题结束返回错误: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("提交结束后批次仍未返回")
	}
}
