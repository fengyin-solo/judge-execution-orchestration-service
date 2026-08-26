package model

import (
	"time"
)

type JudgeResult struct {
	ID            string    `json:"id"`
	SubmissionID  string    `json:"submission_id"`
	TestCaseID    string    `json:"test_case_id"`
	Verdict       string    `json:"verdict"`
	TimeMs        int       `json:"time_ms"`
	MemoryMb      int       `json:"memory_mb"`
	Message       string    `json:"message"`
	CreatedAt     time.Time `json:"created_at"`
}

func (j *JudgeResult) Validate() error {
	if j.SubmissionID == "" {
		return NewValidationError("submission_id", "提交ID不能为空")
	}
	if j.TestCaseID == "" {
		return NewValidationError("test_case_id", "测试用例ID不能为空")
	}
	if j.Verdict == "" {
		return NewValidationError("verdict", "判题结果不能为空")
	}
	return nil
}

type JudgeResultFilter struct {
	SubmissionID string
	Verdict      string
}

func (f JudgeResultFilter) Match(j *JudgeResult) bool {
	if f.SubmissionID != "" && j.SubmissionID != f.SubmissionID {
		return false
	}
	if f.Verdict != "" && j.Verdict != f.Verdict {
		return false
	}
	return true
}
