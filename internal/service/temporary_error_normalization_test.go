package service

import (
	"errors"
	"onlinejudge/internal/execution"
	"testing"
)

func TestNormalizedFailureKeepsTemporaryType(t *testing.T) {
	svc := NewExecutionService(1)
	cause := errors.New("compiler busy")
	temporary := &execution.TemporaryError{Kind: "compiler_busy", RetryAfter: 7, Err: cause}
	normalized := svc.NormalizeBackendError(temporary)
	var got *execution.TemporaryError
	if !errors.As(normalized, &got) {
		t.Fatalf("临时错误类型丢失: %v", normalized)
	}
	if got.RetryAfter != 7 {
		t.Fatalf("重试间隔丢失: %d", got.RetryAfter)
	}
	if !errors.Is(normalized, cause) {
		t.Fatalf("原始错误链丢失: %v", normalized)
	}
}
