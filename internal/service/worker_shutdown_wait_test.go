package service

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestShutdownWaitsForActiveWorkers(t *testing.T) {
	svc := NewExecutionService(1)
	var workers sync.WaitGroup
	workers.Add(1)
	release := make(chan struct{})
	go func() { defer workers.Done(); <-release }()
	done := make(chan error, 1)
	go func() { done <- svc.WaitForShutdown(context.Background(), &workers) }()
	select {
	case err := <-done:
		t.Fatalf("worker 完成前 shutdown 返回: %v", err)
	case <-time.After(80 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown 返回错误: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker 完成后 shutdown 仍等待")
	}
}
