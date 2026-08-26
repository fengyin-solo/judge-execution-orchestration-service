package service

import (
	"onlinejudge/internal/execution"
	"testing"
)

func TestDeliveryVerdictOwnsOutputs(t *testing.T) {
	svc := NewExecutionService(1)
	verdict := execution.Verdict{TaskID: "delivery-copy", Version: 1, Status: "accepted", Outputs: [][]byte{[]byte("raw-output")}}
	frozen := svc.FreezeVerdictForDelivery(verdict)
	copy(verdict.Outputs[0], []byte("formatted!"))
	if string(frozen.Outputs[0]) != "raw-output" {
		t.Fatalf("排队回执被格式化线程覆盖: %q", frozen.Outputs[0])
	}
}
