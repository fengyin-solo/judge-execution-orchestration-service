package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestQueuedSourceOwnsInputBuffer(t *testing.T) {
	svc := NewExecutionService(1)
	source := []byte("package main")
	labels := map[string]string{"language": "go"}
	task := execution.Task{ID: "queued-source", Source: source, Labels: labels}
	svc.QueueSubmission(task)
	copy(source, []byte("broken code!"))
	labels["language"] = "rust"
	queued, ok := svc.LoadQueuedSubmission(task.ID)
	if !ok {
		t.Fatal("入队提交没有保存")
	}
	if string(queued.Source) != "package main" {
		t.Fatalf("排队源码被输入缓冲覆盖: %q", queued.Source)
	}
	if queued.Labels["language"] != "go" {
		t.Fatalf("排队语言标签被后续请求覆盖: %q", queued.Labels["language"])
	}
}
