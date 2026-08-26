package model

import "time"

type Rating struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	ContestID    string    `json:"contest_id,omitempty"`
	RatingBefore int       `json:"rating_before"`
	RatingAfter  int       `json:"rating_after"`
	Delta        int       `json:"delta"`
	CreatedAt    time.Time `json:"created_at"`
}

func (r *Rating) Validate() error {
	if r.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	return nil
}

type RatingFilter struct {
	UserID    string
	ContestID string
}

func (f RatingFilter) Match(r *Rating) bool {
	if f.UserID != "" && r.UserID != f.UserID {
		return false
	}
	if f.ContestID != "" && r.ContestID != f.ContestID {
		return false
	}
	return true
}
