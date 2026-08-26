package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateDiscussion(input model.Discussion) (*model.Discussion, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetProblem(input.ProblemID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("problem_id", "题目不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("user_id", "用户不存在")
		}
		return nil, err
	}
	d := &model.Discussion{
		ID:        idgen.Hex(),
		ProblemID: input.ProblemID,
		UserID:    input.UserID,
		Title:     input.Title,
		Content:   input.Content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateDiscussion(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDiscussion(id string) (*model.Discussion, error) {
	return s.store.GetDiscussion(id)
}

func (s *Service) ListDiscussions(filter model.DiscussionFilter, page, size int) ([]*model.Discussion, int, error) {
	all := s.store.ListDiscussions()
	matched := make([]*model.Discussion, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Discussion{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateDiscussion(id string, input model.Discussion) (*model.Discussion, error) {
	d, err := s.store.GetDiscussion(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		d.Title = input.Title
	}
	if input.Content != "" {
		d.Content = input.Content
	}
	d.UpdatedAt = time.Now()
	if err := d.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDiscussion(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) DeleteDiscussion(id string) error {
	return s.store.DeleteDiscussion(id)
}
