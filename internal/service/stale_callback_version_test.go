package service

import "testing"

func TestStaleCallbackCannotAdvanceState(t *testing.T) {
	svc := NewExecutionService(1)
	if !svc.ApplyJudgeCallback("stale-callback", 2, "running", false) {
		t.Fatal("版本 2 状态没有写入")
	}
	if svc.ApplyJudgeCallback("stale-callback", 1, "queued", false) {
		t.Fatal("版本 1 延迟回调被接受")
	}
	version, status, _ := svc.JudgeState("stale-callback")
	if version != 2 || status != "running" {
		t.Fatalf("旧回调改写状态: version=%d status=%s", version, status)
	}
}
