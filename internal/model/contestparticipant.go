package model

import "time"

type ContestParticipant struct {
	ID           string    `json:"id"`
	ContestID    string    `json:"contest_id"`
	UserID       string    `json:"user_id"`
	RegisteredAt time.Time `json:"registered_at"`
	Score        int       `json:"score"`
	Rank         int       `json:"rank"`
	CreatedAt    time.Time `json:"created_at"`
}

func (cp *ContestParticipant) Validate() error {
	if cp.ContestID == "" {
		return NewValidationError("contest_id", "比赛ID不能为空")
	}
	if cp.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	return nil
}

type ContestParticipantFilter struct {
	ContestID string
	UserID    string
}

func (f ContestParticipantFilter) Match(cp *ContestParticipant) bool {
	if f.ContestID != "" && cp.ContestID != f.ContestID {
		return false
	}
	if f.UserID != "" && cp.UserID != f.UserID {
		return false
	}
	return true
}
