package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestFailedPlanDoesNotEnterQueue(t *testing.T) {
	svc := NewExecutionService(1)
	task, err := svc.BuildExecutionTask(func(task *execution.Task) {
		task.ID = "partial-plan"
		task.Source = []byte("half-written")
		panic("builder stopped")
	})
	if err == nil {
		t.Fatal("执行计划构建失败却没有返回错误")
	}
	if task.ID != "" || len(task.Source) != 0 {
		t.Fatalf("失败计划返回了半成品: %#v", task)
	}
	if _, ok := svc.LoadQueuedSubmission("partial-plan"); ok {
		t.Fatal("失败计划被写入了等待队列")
	}
}
