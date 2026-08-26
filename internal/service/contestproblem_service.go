package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateContestProblem(input model.ContestProblem) (*model.ContestProblem, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetContest(input.ContestID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("contest_id", "比赛不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetProblem(input.ProblemID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("problem_id", "题目不存在")
		}
		return nil, err
	}
	cp := &model.ContestProblem{
		ID:        idgen.Hex(),
		ContestID: input.ContestID,
		ProblemID: input.ProblemID,
		SortOrder: input.SortOrder,
		Score:     input.Score,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateContestProblem(cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func (s *Service) GetContestProblem(id string) (*model.ContestProblem, error) {
	return s.store.GetContestProblem(id)
}

func (s *Service) ListContestProblems(filter model.ContestProblemFilter, page, size int) ([]*model.ContestProblem, int, error) {
	all := s.store.ListContestProblems()
	matched := make([]*model.ContestProblem, 0, len(all))
	for _, cp := range all {
		if filter.Match(cp) {
			matched = append(matched, cp)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].SortOrder < matched[j].SortOrder
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ContestProblem{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateContestProblem(id string, input model.ContestProblem) (*model.ContestProblem, error) {
	cp, err := s.store.GetContestProblem(id)
	if err != nil {
		return nil, err
	}
	if input.SortOrder >= 0 {
		cp.SortOrder = input.SortOrder
	}
	if input.Score >= 0 {
		cp.Score = input.Score
	}
	if err := cp.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateContestProblem(cp); err != nil {
		return nil, err
	}
	return cp, nil
}

func (s *Service) DeleteContestProblem(id string) error {
	return s.store.DeleteContestProblem(id)
}
