package service

import (
	"context"
	"onlinejudge/internal/execution"
	"testing"
)

func TestRetryKeepsStableSubmissionKey(t *testing.T) {
	svc := NewExecutionService(1)
	task := execution.Task{ID: "retry-stable"}
	var ids []string
	err := svc.RetrySubmission(context.Background(), task, func(_ context.Context, attempt execution.Task) error {
		ids = append(ids, attempt.ID)
		if len(ids) == 1 {
			return &execution.TemporaryError{Kind: "busy", Err: context.DeadlineExceeded}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("重试最终失败: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("后端调用次数: %d", len(ids))
	}
	if ids[0] != "retry-stable" || ids[1] != "retry-stable" {
		t.Fatalf("重试标识发生变化: %v", ids)
	}
}
