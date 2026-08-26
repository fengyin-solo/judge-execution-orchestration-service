package model

import (
	"time"
)

type TestCase struct {
	ID             string    `json:"id"`
	ProblemID      string    `json:"problem_id"`
	Input          string    `json:"input"`
	ExpectedOutput string    `json:"expected_output"`
	Score          int       `json:"score"`
	IsSample       bool      `json:"is_sample"`
	CreatedAt      time.Time `json:"created_at"`
}

func (t *TestCase) Validate() error {
	if t.ProblemID == "" {
		return NewValidationError("problem_id", "题目ID不能为空")
	}
	if t.Score < 0 {
		t.Score = 0
	}
	return nil
}

type TestCaseFilter struct {
	ProblemID string
	IsSample  *bool
}

func (f TestCaseFilter) Match(t *TestCase) bool {
	if f.ProblemID != "" && t.ProblemID != f.ProblemID {
		return false
	}
	if f.IsSample != nil && t.IsSample != *f.IsSample {
		return false
	}
	return true
}
