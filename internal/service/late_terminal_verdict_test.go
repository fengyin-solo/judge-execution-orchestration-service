package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestTerminalVerdictRejectsLateResult(t *testing.T) {
	svc := NewExecutionService(1)
	if !svc.StoreTerminalVerdict(execution.Verdict{TaskID: "late-terminal", Version: 3, Status: "accepted"}) {
		t.Fatal("accepted 终态写入失败")
	}
	if svc.HandleLateVerdict(execution.Verdict{TaskID: "late-terminal", Version: 4, Status: "timeout"}) {
		t.Fatal("终态后的 timeout 被接受")
	}
	cached, _ := svc.LoadVerdict("late-terminal")
	if cached.Status != "accepted" {
		t.Fatalf("终态被迟到结果覆盖: %s", cached.Status)
	}
}
