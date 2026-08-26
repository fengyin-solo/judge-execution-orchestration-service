package service

import (
	"sort"
	"time"

	"onlinejudge/internal/model"
	"onlinejudge/internal/store"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateTestCase(input model.TestCase) (*model.TestCase, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetProblem(input.ProblemID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("problem_id", "题目不存在")
		}
		return nil, err
	}
	t := &model.TestCase{
		ID:             idgen.Hex(),
		ProblemID:      input.ProblemID,
		Input:          input.Input,
		ExpectedOutput: input.ExpectedOutput,
		Score:          input.Score,
		IsSample:       input.IsSample,
		CreatedAt:      time.Now(),
	}
	if err := s.store.CreateTestCase(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) GetTestCase(id string) (*model.TestCase, error) {
	return s.store.GetTestCase(id)
}

func (s *Service) ListTestCases(filter model.TestCaseFilter, page, size int) ([]*model.TestCase, int, error) {
	all := s.store.ListTestCases()
	matched := make([]*model.TestCase, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.TestCase{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTestCase(id string, input model.TestCase) (*model.TestCase, error) {
	t, err := s.store.GetTestCase(id)
	if err != nil {
		return nil, err
	}
	if input.Input != "" {
		t.Input = input.Input
	}
	if input.ExpectedOutput != "" {
		t.ExpectedOutput = input.ExpectedOutput
	}
	if input.Score >= 0 {
		t.Score = input.Score
	}
	t.IsSample = input.IsSample
	if err := t.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTestCase(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteTestCase(id string) error {
	return s.store.DeleteTestCase(id)
}
