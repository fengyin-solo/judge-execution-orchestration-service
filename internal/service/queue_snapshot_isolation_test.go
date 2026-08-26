package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestQueueSnapshotCannotDeleteLiveTask(t *testing.T) {
	svc := NewExecutionService(1)
	svc.QueueSubmission(execution.Task{ID: "snapshot-task", Source: []byte("alpha"), Labels: map[string]string{"lane": "fast"}})
	snapshot := svc.SnapshotQueue()
	item := snapshot["snapshot-task"]
	item.Source[0] = 'X'
	snapshot["snapshot-task"] = item
	delete(snapshot, "snapshot-task")
	live, ok := svc.LoadQueuedSubmission("snapshot-task")
	if !ok {
		t.Fatal("删除快照时真实队列任务也被删除")
	}
	if string(live.Source) != "alpha" {
		t.Fatalf("修改快照时真实源码也变化: %q", live.Source)
	}
}
