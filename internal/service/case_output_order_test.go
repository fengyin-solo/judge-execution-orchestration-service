package service

import (
	"context"
	"onlinejudge/internal/execution"
	"testing"
	"time"
)

func TestCaseOutputsKeepInputOrder(t *testing.T) {
	svc := NewExecutionService(1)
	task := execution.Task{ID: "ordered-cases", Inputs: [][]byte{[]byte("slow"), []byte("fast")}}
	verdict, err := svc.ExecuteTestCases(context.Background(), task, func(_ context.Context, input []byte) ([]byte, error) {
		if string(input) == "slow" {
			time.Sleep(80 * time.Millisecond)
		} else {
			time.Sleep(5 * time.Millisecond)
		}
		return append(append([]byte(nil), input...), []byte("-out")...), nil
	})
	if err != nil {
		t.Fatalf("执行用例失败: %v", err)
	}
	if string(verdict.Outputs[0]) != "slow-out" || string(verdict.Outputs[1]) != "fast-out" {
		t.Fatalf("输出顺序错挂: %q %q", verdict.Outputs[0], verdict.Outputs[1])
	}
}
