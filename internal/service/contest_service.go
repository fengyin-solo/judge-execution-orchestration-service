package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateContest(input model.Contest) (*model.Contest, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.CreatedBy); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("created_by", "创建者不存在")
		}
		return nil, err
	}
	c := &model.Contest{
		ID:          idgen.Hex(),
		Title:       input.Title,
		Description: input.Description,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
		Status:      input.Status,
		CreatedBy:   input.CreatedBy,
		CreatedAt:   time.Now(),
	}
	if err := s.store.CreateContest(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetContest(id string) (*model.Contest, error) {
	return s.store.GetContest(id)
}

func (s *Service) ListContests(filter model.ContestFilter, page, size int) ([]*model.Contest, int, error) {
	all := s.store.ListContests()
	matched := make([]*model.Contest, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Contest{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateContest(id string, input model.Contest) (*model.Contest, error) {
	c, err := s.store.GetContest(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		c.Title = input.Title
	}
	if input.Description != "" {
		c.Description = input.Description
	}
	if !input.StartTime.IsZero() {
		c.StartTime = input.StartTime
	}
	if !input.EndTime.IsZero() {
		c.EndTime = input.EndTime
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateContest(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) DeleteContest(id string) error {
	return s.store.DeleteContest(id)
}

func (s *Service) TransitionContestStatus(id, to string) (*model.Contest, error) {
	c, err := s.store.GetContest(id)
	if err != nil {
		return nil, err
	}
	if !model.ContestCanTransition(c.Status, to) {
		return nil, model.NewValidationError("status", "非法状态流转")
	}
	c.Status = to
	if err := s.store.UpdateContest(c); err != nil {
		return nil, err
	}
	if to == model.ContestFinished {
		_ = s.recalcContestRanks(id)
		_ = s.updateRatingsAfterContest(id)
	}
	return c, nil
}

func (s *Service) updateRatingsAfterContest(contestID string) error {
	participants := s.store.ListContestParticipants()
	var list []*model.ContestParticipant
	for _, p := range participants {
		if p.ContestID == contestID {
			list = append(list, p)
		}
	}
	if len(list) == 0 {
		return nil
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Rank < list[j].Rank
	})
	for i, p := range list {
		user, err := s.store.GetUser(p.UserID)
		if err != nil {
			continue
		}
		delta := 0
		if i == 0 {
			delta = 50
		} else if i == 1 {
			delta = 30
		} else if i == 2 {
			delta = 15
		} else {
			delta = -5
		}
		before := user.Rating
		after := before + delta
		if after < 0 {
			after = 0
		}
		user.Rating = after
		_ = s.store.UpdateUser(user)
		r := &model.Rating{
			ID:           idgen.Hex(),
			UserID:       p.UserID,
			ContestID:    contestID,
			RatingBefore: before,
			RatingAfter:  after,
			Delta:        delta,
			CreatedAt:    time.Now(),
		}
		_ = s.store.CreateRating(r)
	}
	return nil
}
