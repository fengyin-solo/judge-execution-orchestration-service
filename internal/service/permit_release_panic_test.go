package service

import (
	"context"
	"testing"
	"time"
)

func TestPanicReleasesWorkerPermit(t *testing.T) {
	svc := NewExecutionService(1)
	func() {
		defer func() { _ = recover() }()
		_ = svc.RunWithPermit(context.Background(), func(context.Context) error { panic("runner crashed") })
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	release, err := svc.AcquireWorker(ctx)
	if err != nil {
		t.Fatalf("panic 后 worker 槽位未释放: %v", err)
	}
	release()
}
