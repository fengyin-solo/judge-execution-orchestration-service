package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestLoadedVerdictCannotRewriteCache(t *testing.T) {
	svc := NewExecutionService(1)
	svc.StoreVerdict(execution.Verdict{TaskID: "cache-read", Version: 1, Status: "accepted", Outputs: [][]byte{[]byte("secret-output")}})
	first, ok := svc.LoadVerdict("cache-read")
	if !ok {
		t.Fatal("缓存结果不存在")
	}
	copy(first.Outputs[0], []byte("masked-output"))
	again, _ := svc.LoadVerdict("cache-read")
	if string(again.Outputs[0]) != "secret-output" {
		t.Fatalf("查询方改写了缓存输出: %q", again.Outputs[0])
	}
}
