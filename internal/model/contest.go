package model

import (
	"strings"
	"time"
)

const (
	ContestDraft        = "draft"
	ContestRegistration = "registration"
	ContestRunning      = "running"
	ContestFinished     = "finished"
)

var contestTransitions = map[string]map[string]bool{
	ContestDraft:        {ContestRegistration: true},
	ContestRegistration: {ContestRunning: true},
	ContestRunning:      {ContestFinished: true},
}

func ContestCanTransition(from, to string) bool {
	if m, ok := contestTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Contest struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Status      string    `json:"status"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func (c *Contest) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	if c.Title == "" {
		return NewValidationError("title", "比赛标题不能为空")
	}
	if c.Status == "" {
		c.Status = ContestDraft
	}
	if c.Status != ContestDraft && c.Status != ContestRegistration && c.Status != ContestRunning && c.Status != ContestFinished {
		return NewValidationError("status", "比赛状态不合法")
	}
	if c.CreatedBy == "" {
		return NewValidationError("created_by", "创建者不能为空")
	}
	if !c.StartTime.IsZero() && !c.EndTime.IsZero() && !c.EndTime.After(c.StartTime) {
		return NewValidationError("end_time", "结束时间必须晚于开始时间")
	}
	return nil
}

type ContestFilter struct {
	Status    string
	CreatedBy string
	Keyword   string
}

func (f ContestFilter) Match(c *Contest) bool {
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.CreatedBy != "" && c.CreatedBy != f.CreatedBy {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Title), k) {
			return false
		}
	}
	return true
}
