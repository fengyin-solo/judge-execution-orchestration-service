package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateContestParticipant(input model.ContestParticipant) (*model.ContestParticipant, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetContest(input.ContestID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("contest_id", "比赛不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("user_id", "用户不存在")
		}
		return nil, err
	}
	participants := s.store.ListContestParticipants()
	for _, p := range participants {
		if p.ContestID == input.ContestID && p.UserID == input.UserID {
			return nil, store.ErrConflict
		}
	}
	cp := &model.ContestParticipant{
		ID:           idgen.Hex(),
		ContestID:    input.ContestID,
		UserID:       input.UserID,
		RegisteredAt: time.Now(),
		Score:        0,
		Rank:         0,
		CreatedAt:    time.Now(),
	}
	if err := s.store.CreateContestParticipant(cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func (s *Service) GetContestParticipant(id string) (*model.ContestParticipant, error) {
	return s.store.GetContestParticipant(id)
}

func (s *Service) ListContestParticipants(filter model.ContestParticipantFilter, page, size int) ([]*model.ContestParticipant, int, error) {
	all := s.store.ListContestParticipants()
	matched := make([]*model.ContestParticipant, 0, len(all))
	for _, cp := range all {
		if filter.Match(cp) {
			matched = append(matched, cp)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].Score != matched[j].Score {
			return matched[i].Score > matched[j].Score
		}
		return matched[i].RegisteredAt.Before(matched[j].RegisteredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ContestParticipant{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateContestParticipant(id string, input model.ContestParticipant) (*model.ContestParticipant, error) {
	cp, err := s.store.GetContestParticipant(id)
	if err != nil {
		return nil, err
	}
	if input.Score >= 0 {
		cp.Score = input.Score
	}
	if input.Rank >= 0 {
		cp.Rank = input.Rank
	}
	if err := cp.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateContestParticipant(cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func (s *Service) DeleteContestParticipant(id string) error {
	return s.store.DeleteContestParticipant(id)
}
