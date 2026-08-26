package service

import (
	"sort"

	"onlinejudge/internal/model"
	"onlinejudge/pkg/idgen"
)

func (s *Service) CreateRating(input model.Rating) (*model.Rating, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	r := &model.Rating{
		ID:           idgen.Hex(),
		UserID:       input.UserID,
		ContestID:    input.ContestID,
		RatingBefore: input.RatingBefore,
		RatingAfter:  input.RatingAfter,
		Delta:        input.Delta,
		CreatedAt:    input.CreatedAt,
	}
	if err := s.store.CreateRating(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) GetRating(id string) (*model.Rating, error) {
	return s.store.GetRating(id)
}

func (s *Service) ListRatings(filter model.RatingFilter, page, size int) ([]*model.Rating, int, error) {
	all := s.store.ListRatings()
	matched := make([]*model.Rating, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Rating{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRating(id string, input model.Rating) (*model.Rating, error) {
	r, err := s.store.GetRating(id)
	if err != nil {
		return nil, err
	}
	if input.RatingBefore >= 0 {
		r.RatingBefore = input.RatingBefore
	}
	if input.RatingAfter >= 0 {
		r.RatingAfter = input.RatingAfter
	}
	r.Delta = r.RatingAfter - r.RatingBefore
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRating(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteRating(id string) error {
	return s.store.DeleteRating(id)
}
