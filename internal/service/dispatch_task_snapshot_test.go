package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestDispatchSnapshotOwnsTaskData(t *testing.T) {
	task := execution.Task{ID: "dispatch-copy", Source: []byte("alpha"), Inputs: [][]byte{[]byte("input-a")}, Labels: map[string]string{"language": "go"}}
	svc := NewExecutionService(1)
	snap := svc.FreezeForDispatch(task)
	task.Source[0] = 'X'
	task.Inputs[0][0] = 'Y'
	task.Labels["language"] = "rust"
	if string(snap.Source) != "alpha" {
		t.Fatalf("分派源码被覆盖: %q", snap.Source)
	}
	if string(snap.Inputs[0]) != "input-a" {
		t.Fatalf("分派输入被覆盖: %q", snap.Inputs[0])
	}
	if snap.Labels["language"] != "go" {
		t.Fatalf("分派标签被覆盖: %q", snap.Labels["language"])
	}
}
