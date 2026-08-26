package model

import (
	"strings"
	"time"
)

const (
	SubmissionPending             = "pending"
	SubmissionJudging             = "judging"
	SubmissionAccepted            = "accepted"
	SubmissionWrongAnswer         = "wrong_answer"
	SubmissionTimeLimitExceeded   = "time_limit_exceeded"
	SubmissionMemoryLimitExceeded = "memory_limit_exceeded"
	SubmissionRuntimeError        = "runtime_error"
	SubmissionCompileError        = "compile_error"
)

var submissionTransitions = map[string]map[string]bool{
	SubmissionPending: {
		SubmissionJudging: true,
	},
	SubmissionJudging: {
		SubmissionAccepted:            true,
		SubmissionWrongAnswer:         true,
		SubmissionTimeLimitExceeded:   true,
		SubmissionMemoryLimitExceeded: true,
		SubmissionRuntimeError:        true,
		SubmissionCompileError:        true,
	},
}

func SubmissionCanTransition(from, to string) bool {
	if m, ok := submissionTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Submission struct {
	ID        string    `json:"id"`
	ProblemID string    `json:"problem_id"`
	UserID    string    `json:"user_id"`
	ContestID string    `json:"contest_id,omitempty"`
	Language  string    `json:"language"`
	Code      string    `json:"code"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Submission) Validate() error {
	if s.ProblemID == "" {
		return NewValidationError("problem_id", "题目ID不能为空")
	}
	if s.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	s.Language = strings.TrimSpace(s.Language)
	if s.Language == "" {
		return NewValidationError("language", "编程语言不能为空")
	}
	if s.Code == "" {
		return NewValidationError("code", "代码不能为空")
	}
	if s.Status == "" {
		s.Status = SubmissionPending
	}
	if !isValidSubmissionStatus(s.Status) {
		return NewValidationError("status", "提交状态不合法")
	}
	return nil
}

func isValidSubmissionStatus(status string) bool {
	switch status {
	case SubmissionPending, SubmissionJudging, SubmissionAccepted, SubmissionWrongAnswer,
		SubmissionTimeLimitExceeded, SubmissionMemoryLimitExceeded, SubmissionRuntimeError, SubmissionCompileError:
		return true
	}
	return false
}

type SubmissionFilter struct {
	ProblemID string
	UserID    string
	ContestID string
	Language  string
	Status    string
}

func (f SubmissionFilter) Match(s *Submission) bool {
	if f.ProblemID != "" && s.ProblemID != f.ProblemID {
		return false
	}
	if f.UserID != "" && s.UserID != f.UserID {
		return false
	}
	if f.ContestID != "" && s.ContestID != f.ContestID {
		return false
	}
	if f.Language != "" && s.Language != f.Language {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	return true
}
