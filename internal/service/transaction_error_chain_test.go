package service

import (
	"errors"
	"onlinejudge/internal/execution"
	"testing"
)

type failingResultTx struct {
	rollbackErr error
	rolledBack  bool
}

func (tx *failingResultTx) Commit() error   { return nil }
func (tx *failingResultTx) Rollback() error { tx.rolledBack = true; return tx.rollbackErr }

func TestResultTransactionKeepsSaveError(t *testing.T) {
	svc := NewExecutionService(1)
	saveErr := errors.New("save verdict failed")
	cleanupErr := errors.New("rollback failed")
	tx := &failingResultTx{rollbackErr: cleanupErr}
	err := svc.InResultTransaction(func() (execution.Transaction, error) { return tx, nil }, func(execution.Transaction) error { return saveErr })
	if !tx.rolledBack {
		t.Fatal("保存失败后没有执行回滚")
	}
	if !errors.Is(err, saveErr) {
		t.Fatalf("事务返回值丢失了保存错误: %v", err)
	}
}
