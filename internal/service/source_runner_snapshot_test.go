package service

import (
	"context"
	"onlinejudge/internal/execution"
	"testing"
)

func TestSourceRunnerReceivesImmutableSnapshot(t *testing.T) {
	svc := NewExecutionService(1)
	task := execution.Task{ID: "source-snapshot", Source: []byte("package main")}
	started := make(chan struct{})
	release := make(chan struct{})
	got := make(chan string, 1)
	go func() {
		out, _ := svc.ExecuteSourceSnapshot(context.Background(), task, func(_ context.Context, input []byte) ([]byte, error) {
			close(started)
			<-release
			got <- string(input)
			return nil, nil
		})
		_ = out
	}()
	<-started
	copy(task.Source, []byte("broken code!"))
	close(release)
	if value := <-got; value != "package main" {
		t.Fatalf("runner 读到被覆盖源码: %q", value)
	}
}
