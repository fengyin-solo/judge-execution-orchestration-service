package service

import (
	"sort"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateJudgeResult(input model.JudgeResult) (*model.JudgeResult, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	j := &model.JudgeResult{
		ID:           idgen.Hex(),
		SubmissionID: input.SubmissionID,
		TestCaseID:   input.TestCaseID,
		Verdict:      input.Verdict,
		TimeMs:       input.TimeMs,
		MemoryMb:     input.MemoryMb,
		Message:      input.Message,
		CreatedAt:    input.CreatedAt,
	}
	if err := s.store.CreateJudgeResult(j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *Service) GetJudgeResult(id string) (*model.JudgeResult, error) {
	return s.store.GetJudgeResult(id)
}

func (s *Service) ListJudgeResults(filter model.JudgeResultFilter, page, size int) ([]*model.JudgeResult, int, error) {
	all := s.store.ListJudgeResults()
	matched := make([]*model.JudgeResult, 0, len(all))
	for _, j := range all {
		if filter.Match(j) {
			matched = append(matched, j)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.JudgeResult{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateJudgeResult(id string, input model.JudgeResult) (*model.JudgeResult, error) {
	j, err := s.store.GetJudgeResult(id)
	if err != nil {
		return nil, err
	}
	if input.Verdict != "" {
		j.Verdict = input.Verdict
	}
	if input.TimeMs >= 0 {
		j.TimeMs = input.TimeMs
	}
	if input.MemoryMb >= 0 {
		j.MemoryMb = input.MemoryMb
	}
	if input.Message != "" {
		j.Message = input.Message
	}
	if err := j.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateJudgeResult(j); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *Service) DeleteJudgeResult(id string) error {
	return s.store.DeleteJudgeResult(id)
}
