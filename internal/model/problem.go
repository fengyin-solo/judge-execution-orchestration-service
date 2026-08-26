package model

import (
	"strings"
	"time"
)

const (
	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"
)

const (
	ProblemDraft     = "draft"
	ProblemPublished = "published"
	ProblemHidden    = "hidden"
)

var problemTransitions = map[string]map[string]bool{
	ProblemDraft:     {ProblemPublished: true},
	ProblemPublished: {ProblemHidden: true},
	ProblemHidden:    {ProblemPublished: true},
}

func ProblemCanTransition(from, to string) bool {
	if m, ok := problemTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Problem struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Difficulty     string    `json:"difficulty"`
	Status         string    `json:"status"`
	TimeLimitMs    int       `json:"time_limit_ms"`
	MemoryLimitMb  int       `json:"memory_limit_mb"`
	AuthorID       string    `json:"author_id"`
	Tags           []string  `json:"tags"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (p *Problem) Validate() error {
	p.Title = strings.TrimSpace(p.Title)
	if p.Title == "" {
		return NewValidationError("title", "题目标题不能为空")
	}
	if p.Difficulty == "" {
		p.Difficulty = DifficultyEasy
	}
	if p.Difficulty != DifficultyEasy && p.Difficulty != DifficultyMedium && p.Difficulty != DifficultyHard {
		return NewValidationError("difficulty", "难度不合法")
	}
	if p.Status == "" {
		p.Status = ProblemDraft
	}
	if p.Status != ProblemDraft && p.Status != ProblemPublished && p.Status != ProblemHidden {
		return NewValidationError("status", "题目状态不合法")
	}
	if p.TimeLimitMs <= 0 {
		p.TimeLimitMs = 1000
	}
	if p.MemoryLimitMb <= 0 {
		p.MemoryLimitMb = 256
	}
	if p.AuthorID == "" {
		return NewValidationError("author_id", "作者不能为空")
	}
	return nil
}

type ProblemFilter struct {
	Difficulty string
	Status     string
	AuthorID   string
	Tag        string
	Keyword    string
}

func (f ProblemFilter) Match(p *Problem) bool {
	if f.Difficulty != "" && p.Difficulty != f.Difficulty {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.AuthorID != "" && p.AuthorID != f.AuthorID {
		return false
	}
	if f.Tag != "" {
		found := false
		for _, t := range p.Tags {
			if t == f.Tag {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Title), k) {
			return false
		}
	}
	return true
}
