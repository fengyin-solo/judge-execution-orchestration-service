package service

import (
	"errors"
	"testing"
)

func TestFailedPublishCanRetrySameEvent(t *testing.T) {
	svc := NewExecutionService(1)
	publishErr := errors.New("publisher unavailable")
	calls := 0
	executed, err := svc.PublishTerminalOnce("event-key", func() error { calls++; return publishErr })
	if executed || !errors.Is(err, publishErr) {
		t.Fatalf("首次发布结果错误: executed=%v err=%v", executed, err)
	}
	executed, err = svc.PublishTerminalOnce("event-key", func() error { calls++; return nil })
	if err != nil || !executed {
		t.Fatalf("失败后同键没有重试: executed=%v err=%v", executed, err)
	}
	if calls != 2 {
		t.Fatalf("实际发布次数: %d", calls)
	}
}
