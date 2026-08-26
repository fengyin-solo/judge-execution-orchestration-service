package store

import "onlinejudge/internal/model"

func (s *MemoryStore) CreateRating(r *model.Rating) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ratings[r.ID] = r
	return nil
}

func (s *MemoryStore) GetRating(id string) (*model.Rating, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.ratings[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListRatings() []*model.Rating {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Rating, 0, len(s.ratings))
	for _, r := range s.ratings {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) UpdateRating(r *model.Rating) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ratings[r.ID]; !ok {
		return ErrNotFound
	}
	s.ratings[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteRating(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ratings[id]; !ok {
		return ErrNotFound
	}
	delete(s.ratings, id)
	return nil
}
