package model

import "time"

type ContestProblem struct {
	ID        string    `json:"id"`
	ContestID string    `json:"contest_id"`
	ProblemID string    `json:"problem_id"`
	SortOrder int       `json:"sort_order"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

func (cp *ContestProblem) Validate() error {
	if cp.ContestID == "" {
		return NewValidationError("contest_id", "比赛ID不能为空")
	}
	if cp.ProblemID == "" {
		return NewValidationError("problem_id", "题目ID不能为空")
	}
	if cp.Score < 0 {
		cp.Score = 0
	}
	return nil
}

type ContestProblemFilter struct {
	ContestID string
	ProblemID string
}

func (f ContestProblemFilter) Match(cp *ContestProblem) bool {
	if f.ContestID != "" && cp.ContestID != f.ContestID {
		return false
	}
	if f.ProblemID != "" && cp.ProblemID != f.ProblemID {
		return false
	}
	return true
}
