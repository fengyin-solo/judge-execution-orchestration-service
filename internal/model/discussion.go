package model

import (
	"strings"
	"time"
)

type Discussion struct {
	ID        string    `json:"id"`
	ProblemID string    `json:"problem_id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (d *Discussion) Validate() error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		return NewValidationError("title", "讨论标题不能为空")
	}
	if d.Content == "" {
		return NewValidationError("content", "内容不能为空")
	}
	if d.ProblemID == "" {
		return NewValidationError("problem_id", "题目ID不能为空")
	}
	if d.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	return nil
}

type DiscussionFilter struct {
	ProblemID string
	UserID    string
	Keyword   string
}

func (f DiscussionFilter) Match(d *Discussion) bool {
	if f.ProblemID != "" && d.ProblemID != f.ProblemID {
		return false
	}
	if f.UserID != "" && d.UserID != f.UserID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(d.Title), k) &&
			!strings.Contains(strings.ToLower(d.Content), k) {
			return false
		}
	}
	return true
}
