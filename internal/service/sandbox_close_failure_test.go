package service

import (
	"errors"
	"onlinejudge/internal/execution"
	"testing"
)

type countedSandbox struct{ closed int }

func (r *countedSandbox) Close() error { r.closed++; return nil }
func TestSandboxClosesAfterRunFailure(t *testing.T) {
	svc := NewExecutionService(1)
	resource := &countedSandbox{}
	runErr := errors.New("sandbox run failed")
	err := svc.WithSandbox(func() (execution.Resource, error) { return resource, nil }, func(execution.Resource) error { return runErr })
	if !errors.Is(err, runErr) {
		t.Fatalf("沙箱执行错误丢失: %v", err)
	}
	if resource.closed != 1 {
		t.Fatalf("执行失败后沙箱关闭次数: %d", resource.closed)
	}
}
