package service

import (
	"context"
	"onlinejudge/internal/execution"
	"testing"
)

func TestArtifactDeliveryOwnsPayload(t *testing.T) {
	svc := NewExecutionService(1)
	task := execution.Task{ID: "artifact-delivery", Source: []byte("artifact-v1")}
	started := make(chan struct{})
	release := make(chan struct{})
	got := make(chan string, 1)
	go func() {
		_ = svc.DeliverArtifactSnapshot(context.Background(), task, func(_ context.Context, payload []byte) error {
			close(started)
			<-release
			got <- string(payload)
			return nil
		})
	}()
	<-started
	copy(task.Source, []byte("artifact-v2"))
	close(release)
	if value := <-got; value != "artifact-v1" {
		t.Fatalf("上传制品被后续编译覆盖: %q", value)
	}
}
