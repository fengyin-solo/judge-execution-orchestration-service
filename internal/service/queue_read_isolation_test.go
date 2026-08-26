package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestLoadedQueueItemCannotMutateRegistry(t *testing.T) {
	svc := NewExecutionService(1)
	svc.QueueSubmission(execution.Task{ID: "queue-read", Source: []byte("original"), Labels: map[string]string{"language": "go"}})
	first, ok := svc.LoadQueuedSubmission("queue-read")
	if !ok {
		t.Fatal("排队提交没有找到")
	}
	first.Source[0] = 'X'
	first.Labels["debug"] = "on"
	again, _ := svc.LoadQueuedSubmission("queue-read")
	if string(again.Source) != "original" {
		t.Fatalf("外部修改写回了排队源码: %q", again.Source)
	}
	if _, exists := again.Labels["debug"]; exists {
		t.Fatal("外部调试标签写回了注册表")
	}
}
