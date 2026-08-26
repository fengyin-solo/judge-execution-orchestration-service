package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"onlinejudge/internal/execution"
)

func TestCanceledCaseSetStopsRunner(t *testing.T) {
	svc := NewExecutionService(1)
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		_, err := svc.ExecuteTestCases(ctx, execution.Task{ID: "case-set-cancel", Inputs: [][]byte{[]byte("case-a")}}, func(callCtx context.Context, input []byte) ([]byte, error) {
			close(started)
			<-callCtx.Done()
			return nil, callCtx.Err()
		})
		finished <- err
	}()
	<-started
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("取消用例后返回了错误结果: %v", err)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("取消提交后用例执行仍未停止")
	}
}
