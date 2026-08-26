package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestCachedVerdictOwnsRunnerOutput(t *testing.T) {
	svc := NewExecutionService(1)
	output := []byte("first-output")
	svc.StoreVerdict(execution.Verdict{TaskID: "cache-write", Version: 1, Status: "accepted", Outputs: [][]byte{output}})
	copy(output, []byte("later-output"))
	cached, ok := svc.LoadVerdict("cache-write")
	if !ok {
		t.Fatal("判题结果没有写入缓存")
	}
	if string(cached.Outputs[0]) != "first-output" {
		t.Fatalf("缓存输出被 runner 缓冲覆盖: %q", cached.Outputs[0])
	}
}
