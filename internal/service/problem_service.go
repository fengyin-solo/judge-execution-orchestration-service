package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateProblem(input model.Problem) (*model.Problem, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.AuthorID); err != nil {
		return nil, model.NewValidationError("author_id", "作者不存在")
	}
	p := &model.Problem{
		ID:            idgen.Hex(),
		Title:         input.Title,
		Description:   input.Description,
		Difficulty:    input.Difficulty,
		Status:        input.Status,
		TimeLimitMs:   input.TimeLimitMs,
		MemoryLimitMb: input.MemoryLimitMb,
		AuthorID:      input.AuthorID,
		Tags:          input.Tags,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := s.store.CreateProblem(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) GetProblem(id string) (*model.Problem, error) {
	return s.store.GetProblem(id)
}

func (s *Service) ListProblems(filter model.ProblemFilter, page, size int) ([]*model.Problem, int, error) {
	all := s.store.ListProblems()
	matched := make([]*model.Problem, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Problem{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateProblem(id string, input model.Problem) (*model.Problem, error) {
	p, err := s.store.GetProblem(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		p.Title = input.Title
	}
	if input.Description != "" {
		p.Description = input.Description
	}
	if input.Difficulty != "" {
		p.Difficulty = input.Difficulty
	}
	if input.TimeLimitMs > 0 {
		p.TimeLimitMs = input.TimeLimitMs
	}
	if input.MemoryLimitMb > 0 {
		p.MemoryLimitMb = input.MemoryLimitMb
	}
	if len(input.Tags) > 0 {
		p.Tags = input.Tags
	}
	p.UpdatedAt = time.Now()
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateProblem(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeleteProblem(id string) error {
	return s.store.DeleteProblem(id)
}

func (s *Service) TransitionProblemStatus(id, to string) (*model.Problem, error) {
	p, err := s.store.GetProblem(id)
	if err != nil {
		return nil, err
	}
	if !model.ProblemCanTransition(p.Status, to) {
		return nil, model.NewValidationError("status", "非法状态流转")
	}
	p.Status = to
	p.UpdatedAt = time.Now()
	if err := s.store.UpdateProblem(p); err != nil {
		return nil, err
	}
	return p, nil
}
