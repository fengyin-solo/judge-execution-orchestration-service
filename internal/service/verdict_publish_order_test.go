package service

import (
	"context"
	"errors"
	"testing"
)

func TestFailedVerdictSaveDoesNotPublish(t *testing.T) {
	svc := NewExecutionService(1)
	saveErr := errors.New("persist verdict failed")
	published := 0
	err := svc.PersistVerdict(context.Background(), func(context.Context) error { return saveErr }, func(context.Context) error { published++; return nil })
	if !errors.Is(err, saveErr) {
		t.Fatalf("保存错误没有返回: %v", err)
	}
	if published != 0 {
		t.Fatalf("保存失败前已发布结果: %d", published)
	}
}
