package service

import (
	"errors"
	"onlinejudge/internal/execution"
	"testing"
)

type failingCompilerResource struct {
	closeErr error
	closed   int
}

func (r *failingCompilerResource) Close() error { r.closed++; return r.closeErr }
func TestCompilerCloseErrorIsReturned(t *testing.T) {
	svc := NewExecutionService(1)
	closeErr := errors.New("flush compiler output")
	resource := &failingCompilerResource{closeErr: closeErr}
	err := svc.WithCompiler(func() (execution.Resource, error) { return resource, nil }, func(execution.Resource) error { return nil })
	if !errors.Is(err, closeErr) {
		t.Fatalf("编译器关闭错误被吞掉: %v", err)
	}
	if resource.closed != 1 {
		t.Fatalf("编译器关闭次数: %d", resource.closed)
	}
}
