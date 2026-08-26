package model

import (
	"strings"
	"time"
)

const (
	AnnouncementDraft     = "draft"
	AnnouncementPublished = "published"
)

const (
	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
)

type Announcement struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Priority  string    `json:"priority"`
	Status    string    `json:"status"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (a *Announcement) Validate() error {
	a.Title = strings.TrimSpace(a.Title)
	if a.Title == "" {
		return NewValidationError("title", "公告标题不能为空")
	}
	if a.Priority == "" {
		a.Priority = PriorityNormal
	}
	if a.Priority != PriorityLow && a.Priority != PriorityNormal && a.Priority != PriorityHigh {
		return NewValidationError("priority", "优先级不合法")
	}
	if a.Status == "" {
		a.Status = AnnouncementDraft
	}
	if a.Status != AnnouncementDraft && a.Status != AnnouncementPublished {
		return NewValidationError("status", "公告状态不合法")
	}
	if a.CreatedBy == "" {
		return NewValidationError("created_by", "创建者不能为空")
	}
	return nil
}

type AnnouncementFilter struct {
	Status    string
	Priority  string
	CreatedBy string
	Keyword   string
}

func (f AnnouncementFilter) Match(a *Announcement) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Priority != "" && a.Priority != f.Priority {
		return false
	}
	if f.CreatedBy != "" && a.CreatedBy != f.CreatedBy {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Title), k) {
			return false
		}
	}
	return true
}
